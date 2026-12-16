#!/bin/sh
# Builds Extra Blocker and its installation packages. Installs nothing and changes
# no system settings.
#
#   dist/extrablocker-<os>-<arch>      the command for macOS, Linux and Windows
#   dist/extrablockerd-<os>-<arch>     the service, with its own DNS resolver
#   dist/Extra Blocker.app             the desktop app for macOS (Apple Silicon and Intel)
#   dist/Extra Blocker.exe             the desktop app for Windows
#   dist/SHA256SUMS, install.sh, install.ps1
#   dist/santa-<v>.pkg               Santa as North Pole Security signed it, for
#                                    "extrablocker install" from dist/
#   dist/release/                    ready to hand out:
#       ExtraBlocker-<v>-macos.pkg                 double click, administrator once,
#                                                Santa included as a choice
#       ExtraBlocker-<v>-windows-amd64.zip         unpack, double click Install.cmd
#       ExtraBlocker-<v>-linux-<arch>.tar.gz       unpack, sh install.sh
#       SHA256SUMS
#
# Needs Go 1.27+ and, for the macOS app, Apple's Command Line Tools. The Windows app
# gets its icon and manifest from go-winres (go install github.com/tc-hib/go-winres).
# Santa is downloaded once into build/santa/ and checked against santa/santa.txt.
# EXTRABLOCKER_NO_SANTA=1 builds the Mac package without Santa.
set -e
cd "$(dirname "$0")"
export PATH="$HOME/.local/go/bin:$PATH"
VERSION=0.1.0
HOSTARCH=$(uname -m | sed 's/x86_64/amd64/')

echo "== Tests (core parity with the Python controller included)"
go vet ./...
go test ./...

echo "== Command and service for every platform"
mkdir -p dist
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64; do
    os=${target%/*}; arch=${target#*/}
    ext=""; [ "$os" = windows ] && ext=".exe"
    for prog in extrablocker extrablockerd; do
        CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w" -o "dist/$prog-$os-$arch$ext" "./cmd/$prog"
    done
    echo "  $os/$arch"
done
cp "dist/extrablocker-darwin-$HOSTARCH" dist/extrablocker
cp "dist/extrablockerd-darwin-$HOSTARCH" dist/extrablockerd
cp install.sh install.ps1 dist/
(cd dist && shasum -a 256 extrablocker-* extrablockerd-* > SHA256SUMS)

echo "== Santa for the Mac package"
pin() { sed -n "s/^$1 //p" santa/santa.txt; }
SANTA_VERSION=$(pin version); SANTA_FILE=$(pin file); SANTA_URL=$(pin url)
SANTA_SHA256=$(pin sha256); SANTA_TEAM=$(pin team); SANTA_MACOS=$(pin macos)
SANTA_PKG=""
rm -f dist/santa-*.pkg
if [ -n "${EXTRABLOCKER_NO_SANTA:-}" ]; then
    echo "  left out (EXTRABLOCKER_NO_SANTA)"
else
    SANTA_PKG="build/santa/$SANTA_FILE"
    if [ ! -f "$SANTA_PKG" ]; then
        mkdir -p build/santa
        echo "  downloading $SANTA_URL"
        curl -fsSL --retry 2 -o "$SANTA_PKG.part" "$SANTA_URL"
        mv "$SANTA_PKG.part" "$SANTA_PKG"
    fi
    got=$(shasum -a 256 "$SANTA_PKG" | cut -d' ' -f1)
    if [ "$got" != "$SANTA_SHA256" ]; then
        echo "  $SANTA_PKG has checksum $got, santa/santa.txt says $SANTA_SHA256" >&2
        exit 1
    fi
    sig=$(pkgutil --check-signature "$SANTA_PKG" || true)
    if ! printf '%s\n' "$sig" | grep -q "Status: signed by a developer certificate issued by Apple for distribution" ||
       ! printf '%s\n' "$sig" | grep -Eq "^ *1\. Developer ID Installer: .*\($SANTA_TEAM\)\$"; then
        printf '  %s is not signed by team %s:\n%s\n' "$SANTA_PKG" "$SANTA_TEAM" "$sig" >&2
        exit 1
    fi
    notary=$(printf '%s\n' "$sig" | sed -n 's/^ *Notarization: //p')
    cp "$SANTA_PKG" "dist/$SANTA_FILE"
    echo "  $SANTA_FILE: checksum and signature ($SANTA_TEAM) match, notarization: ${notary:-not reported}"
fi

# One file for both kinds of Mac.
lipo -create dist/extrablocker-darwin-arm64 dist/extrablocker-darwin-amd64 -output dist/extrablocker-darwin-universal
lipo -create dist/extrablockerd-darwin-arm64 dist/extrablockerd-darwin-amd64 -output dist/extrablockerd-darwin-universal

echo "== Desktop app for macOS (Wails)"
cd app
# The Command Line Tools SDK here is older than macOS 14: link UniformTypeIdentifiers
# explicitly and let one Security symbol resolve from the system at run time.
LDF="-framework UniformTypeIdentifiers -Wl,-U,_SecTrustCopyCertificateChain"
CGO_LDFLAGS="$LDF" go test -count=1
mkdir -p build
for arch in arm64 amd64; do
    cc="clang -arch arm64"; [ "$arch" = amd64 ] && cc="clang -arch x86_64"
    # A failed build stops here. The linker's warnings about the older SDK are left out.
    CGO_ENABLED=1 GOARCH=$arch CC="$cc" CGO_LDFLAGS="$LDF" \
        go build -tags desktop,production -trimpath -ldflags "-w -s" -o "build/ExtraBlocker-$arch" . \
        > build/go-build.log 2>&1 || { cat build/go-build.log; exit 1; }
    grep -v "was built for newer macOS version" build/go-build.log | grep -v "^# extrablocker/app$" || true
done
rm -f build/ExtraBlocker
lipo -create build/ExtraBlocker-arm64 build/ExtraBlocker-amd64 -output build/ExtraBlocker-universal
APP="../dist/Extra Blocker.app"
rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
cp build/ExtraBlocker-universal "$APP/Contents/MacOS/ExtraBlocker"
# The command inside the bundle: the app runs it as an administrator to unlock.
cp ../dist/extrablocker-darwin-universal "$APP/Contents/Resources/extrablocker"
cp icon/AppIcon.icns "$APP/Contents/Resources/AppIcon.icns"
cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Extra Blocker</string>
<key>CFBundleDisplayName</key><string>Extra Blocker</string>
<key>CFBundleIdentifier</key><string>se.extrablocker.desktop</string>
<key>CFBundleExecutable</key><string>ExtraBlocker</string>
<key>CFBundleIconFile</key><string>AppIcon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$VERSION</string>
<key>CFBundleVersion</key><string>$VERSION</string>
<key>LSMinimumSystemVersion</key><string>12.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
codesign --force --sign - "$APP" >/dev/null 2>&1 || true
echo "  dist/Extra Blocker.app"

echo "== Desktop app for Windows (Wails, no cgo needed)"
WINRES="$HOME/go/bin/go-winres"
if [ -x "$WINRES" ]; then
    "$WINRES" simply --arch amd64 --manifest gui --icon icon/appicon-256.png --product-name "Extra Blocker" \
        --file-description "Extra Blocker" --product-version "$VERSION" --file-version "$VERSION" --original-filename "Extra Blocker.exe"
else
    echo "  go-winres is missing: the Windows app gets no icon or manifest"
fi
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags desktop,production -trimpath -ldflags "-s -w -H windowsgui" -o "../dist/Extra Blocker.exe" .
rm -f rsrc_windows_amd64.syso
echo "  dist/Extra Blocker.exe"
cd ..

echo "== Release packages"
REL=dist/release
rm -rf "$REL"
mkdir -p "$REL"
STAGE=$(mktemp -d)
crlf() { awk '{ printf "%s\r\n", $0 }' "$1"; }

# macOS: an installer package. The payload is staged in the service folder, and the
# package's postinstall script runs `extrablocker install` from there.
ROOT="$STAGE/macos-root"
INST="$ROOT/Library/Application Support/ExtraBlocker/installer"
mkdir -p "$INST"
cp dist/extrablocker-darwin-universal "$INST/extrablocker"
cp dist/extrablockerd-darwin-universal "$INST/extrablockerd"
ditto "dist/Extra Blocker.app" "$INST/Extra Blocker.app"
pkgbuild --quiet --root "$ROOT" --scripts packaging/macos/scripts --identifier se.extrablocker \
    --version "$VERSION" --install-location / "$STAGE/ExtraBlocker-component.pkg"
if [ -n "$SANTA_PKG" ]; then
    # Santa as a choice of its own: the component inside North Pole Security's
    # package, unchanged. Installer runs it like any other part of the package. Calling
    # installer from our postinstall instead would start one installation inside
    # another. The binaries keep North Pole's code signature, the outer package loses
    # theirs, so the file was checked against the pin above.
    SX="$STAGE/santa-expanded"
    pkgutil --expand "$SANTA_PKG" "$SX"
    if [ "$(ls "$SX" | tr '\n' ' ')" != "Distribution app.pkg " ] ||
       ! grep -q 'identifier="com.northpolesec.santa"' "$SX/app.pkg/PackageInfo"; then
        echo "  $SANTA_FILE is not laid out as expected (one component, com.northpolesec.santa)" >&2
        ls -la "$SX" >&2
        exit 1
    fi
    SANTA_PKG_VERSION=$(sed -n '/<pkg-info/s/.* version="\([^"]*\)".*/\1/p' "$SX/app.pkg/PackageInfo")
    case "$SANTA_PKG_VERSION" in
        "$SANTA_VERSION".*) ;;
        *) echo "  $SANTA_FILE has version $SANTA_PKG_VERSION, santa/santa.txt says $SANTA_VERSION" >&2; exit 1 ;;
    esac
    pkgutil --flatten "$SX/app.pkg" "$STAGE/santa-component.pkg"
    sed -e "s/@VERSION@/$VERSION/g" -e "s/@SANTA_VERSION@/$SANTA_VERSION/g" -e "s/@SANTA_PKG_VERSION@/$SANTA_PKG_VERSION/g" \
        -e "s/@SANTA_MACOS@/$SANTA_MACOS/g" packaging/macos/distribution.xml > "$STAGE/distribution.xml"
else
    sed -e '/<!-- santa -->/,/<!-- end santa -->/d' -e "s/@VERSION@/$VERSION/g" packaging/macos/distribution.xml > "$STAGE/distribution.xml"
fi
# The pages and the choices' texts, one folder per language, with the versions
# filled in.
RES="$STAGE/resources"
cp -R packaging/macos/resources "$RES"
for strings in "$RES"/*.lproj/Localizable.strings; do
    sed -e "s/@VERSION@/$VERSION/g" -e "s/@SANTA_VERSION@/$SANTA_VERSION/g" -e "s/@SANTA_MACOS@/$SANTA_MACOS/g" \
        "$strings" > "$strings.new"
    mv "$strings.new" "$strings"
done
if grep -rq "@[A-Z_]*@" "$STAGE/distribution.xml" "$RES"; then
    echo "  distribution.xml or a Localizable.strings still has a placeholder" >&2
    exit 1
fi
productbuild --quiet --distribution "$STAGE/distribution.xml" --resources "$RES" \
    --package-path "$STAGE" "$REL/ExtraBlocker-$VERSION-macos.pkg"
if [ -n "$SANTA_PKG" ]; then
    # Santa's files must be byte for byte what North Pole signed, and its scripts the
    # same text with the same permissions (pkgutil unpacks and repacks the scripts).
    CX="$STAGE/check"
    pkgutil --expand "$REL/ExtraBlocker-$VERSION-macos.pkg" "$CX"
    for part in Payload Bom PackageInfo; do
        cmp -s "$SX/app.pkg/$part" "$CX/santa-component.pkg/$part" || { echo "  Santa's $part changed in the package" >&2; exit 1; }
    done
    if ! diff -r "$SX/app.pkg/Scripts" "$CX/santa-component.pkg/Scripts" >/dev/null ||
       [ "$(cd "$SX/app.pkg/Scripts" && ls -l | awk '{print $1, $NF}')" != "$(cd "$CX/santa-component.pkg/Scripts" && ls -l | awk '{print $1, $NF}')" ]; then
        echo "  Santa's scripts changed in the package" >&2
        exit 1
    fi
    echo "  Santa $SANTA_PKG_VERSION inside, unchanged"
fi
echo "  $REL/ExtraBlocker-$VERSION-macos.pkg"

# Windows: a folder to unpack, with Install.cmd. Text files get Windows line
# endings, and the PowerShell script and the instructions a UTF-8 mark.
W="ExtraBlocker-$VERSION-windows-amd64"
mkdir -p "$STAGE/$W"
cp dist/extrablocker-windows-amd64.exe "$STAGE/$W/extrablocker.exe"
cp dist/extrablockerd-windows-amd64.exe "$STAGE/$W/extrablockerd.exe"
cp "dist/Extra Blocker.exe" "$STAGE/$W/Extra Blocker.exe"
{ printf '\357\273\277'; crlf install.ps1; } > "$STAGE/$W/install.ps1"
{ printf '\357\273\277'; crlf packaging/windows/INSTALL.txt; } > "$STAGE/$W/INSTALL.txt"
crlf packaging/windows/Install.cmd > "$STAGE/$W/Install.cmd"
(cd "$STAGE/$W" && shasum -a 256 extrablocker.exe extrablockerd.exe > SHA256SUMS)
(cd "$STAGE" && zip -qrX "$W.zip" "$W")
mv "$STAGE/$W.zip" "$REL/"
echo "  $REL/$W.zip"

# Linux: one archive per processor, for desktops and servers.
for arch in amd64 arm64; do
    L="ExtraBlocker-$VERSION-linux-$arch"
    mkdir -p "$STAGE/$L"
    cp "dist/extrablocker-linux-$arch" "$STAGE/$L/extrablocker"
    cp "dist/extrablockerd-linux-$arch" "$STAGE/$L/extrablockerd"
    cp install.sh packaging/linux/INSTALL.txt "$STAGE/$L/"
    (cd "$STAGE/$L" && shasum -a 256 extrablocker extrablockerd > SHA256SUMS)
    COPYFILE_DISABLE=1 tar -C "$STAGE" --uid 0 --gid 0 --uname root --gname root -czf "$REL/$L.tar.gz" "$L"
    echo "  $REL/$L.tar.gz"
done

(cd "$REL" && shasum -a 256 ExtraBlocker-* > SHA256SUMS)
rm -rf "$STAGE"
echo "Nothing was installed."
