<p align="center"><img src="docs/images/banner.jpg" alt="The Extra Blocker shield with its moon in a starry night sky"></p>

<h1 align="center">Extra Blocker</h1>

<p align="center">Protect your attention from addictive algorithms.</p>

**Website: [3h4.github.io/extrablocker](https://3h4.github.io/extrablocker/)**, with the install
line and the documentation in 15 languages.

Extra Blocker blocks websites for the whole computer on a schedule, through its own DNS
resolver, and on a Mac it can stop apps too. It runs beside Cold Turkey Blocker and
reaches what Cold Turkey does not, such as the browsers built into other apps. It has
two goals, equally important: stop the scrolling at night, and do not break the
computer during the working day.

<p align="center"><img src="docs/images/app/en-schedule.png" width="1080" alt="Night blocks sites every day from 22:00 to 06:00"></p>

One Go core, its own DNS resolver, a root service, a command for the terminal, a
desktop app (Wails), installers and the DNS protection, for macOS, Windows and Linux.

**Status (2026-12-16)** Version 0.1.0 is the first public release. This Mac is
used for development and has no current installation. The app, command, service
and resolver have run together in development mode. Linux and Windows have
only been built and unit tested.

| Part | Where | Status |
|---|---|---|
| Core: rules, schedules, padlock rules, Cold Turkey format, text format | `core/` | tested, identical to the Python controller on the real export |
| The resolver (replaces dnsmasq) | `resolver/` | tested, decides exactly like the core, ran against real Cloudflare |
| Pointing system DNS at it and back | `sysdns/` | macOS tested against a fake networksetup and the controller's own file format, and tested in development. Linux and Windows unit tested |
| The root service `extrablockerd` | `cmd/extrablockerd/`, `service/` | tested in development |
| Installing and uninstalling | `install/`, `install.sh`, `install.ps1`, `packaging/` | macOS packaging tested from `dist/` with `install.sh`. Never run on Linux or Windows |
| The command `extrablocker` with a terminal menu | `cmd/extrablocker/` | runs on macOS, builds for Linux and Windows |
| The desktop app (Wails) | `app/` | ran against the dev service, checked page by page. Builds for macOS (Apple Silicon and Intel) and Windows |
| DNS protection plans: browser policy and firewall | `protect/` | tested as plans. The Mac firewall passed a trial on this Mac |
| Everything together | `e2e/` | the real programs, dig and the real export |

The core, the resolver, the service and the command use only Go's standard library.
The desktop app uses Wails v2.

## Build

Go is installed in `~/.local/go` (the official archive from go.dev), and go-winres
in `~/go/bin` (it puts the icon and manifest into the Windows app).

```bash
./build.sh
```

Runs every test, builds `extrablocker` and `extrablockerd` for macOS, Linux and Windows,
the desktop app for macOS (one file for Apple Silicon and Intel) and for Windows, and
the packages to hand out. It installs nothing.

| Package | For | How it installs |
|---|---|---|
| `dist/release/ExtraBlocker-0.1.0-macos.pkg` | macOS 12 and later, Santa from macOS 14 | double click, the administrator once |
| `dist/release/ExtraBlocker-0.1.0-windows-amd64.zip` | Windows 10 and 11 | unpack, double click `Install.cmd` |
| `dist/release/ExtraBlocker-0.1.0-linux-amd64.tar.gz` and `-arm64` | Linux with systemd and nftables, desktops and servers | unpack, `sh install.sh` |

`dist/release/SHA256SUMS` covers the packages. All of them run the same
`extrablocker install`, which shows its plan and changes nothing until it is told to.
The macOS package puts the programs in the service folder and its postinstall script
runs `extrablocker install --yes --no-santa` from there. It also carries Santa, which
stops the apps in the lists, as a choice of its own (see Santa below). Nothing is
signed with a developer certificate yet, so macOS and Windows warn about a downloaded
copy.

Santa is downloaded once into `build/santa/` and checked against `santa/santa.txt`
before it goes anywhere. `EXTRABLOCKER_NO_SANTA=1 ./build.sh` builds the Mac package
without it. `dist/` gets the untouched Santa package too, for `extrablocker install`
from there.

The Linux desktop app needs GTK and WebKit and must be built on Linux. The Linux
packages carry the command (with its menu) and the service.

## Try it without installing

The command has a development mode, a copy of your lists where nothing is blocked.
The app normally shows the install command when the service is absent. Set
`EXTRABLOCKER_POLICY` to a disposable policy JSON file to preview the app in
development mode. Changes are saved to that file and have no effect on DNS.

```bash
dist/extrablocker demo
dist/extrablocker
```

The service in dev mode, as yourself: the policy, the unlock file and the socket live
in one folder, the resolver answers on 127.0.0.1:5354 and the system's DNS is never
touched.

```bash
dist/extrablockerd run --dev /tmp/eb-dev
```

```bash
EXTRABLOCKER_SOCKET=/tmp/eb-dev/extrablocker.sock EXTRABLOCKER_DEV_DIR=/tmp/eb-dev dist/extrablocker status
```

```bash
dig @127.0.0.1 -p 5354 youtube.com
```

The same two variables point the app at the dev service. Leave `EXTRABLOCKER_POLICY`
unset because it selects the file store instead. The development service runs a real
resolver on the chosen port. The app shows Development mode in the sidebar and the
address under DNS protection. Only queries sent to that port use its rules.

In development mode on macOS, the shield in the menu bar opens the desktop
window or creates a list. Each time the menu opens it groups ordinary lists by
the actual clock and pauses, even when the editor simulates another time.
Choose a list to open it or use Add website to focus its block field. The same
domain rules apply. Adding a domain leaves the schedule and any pause intact.
Closing the window keeps the shield available. Quit Extra Blocker exits the app
and leaves any separate service running.

With
`EXTRABLOCKER_PREVIEW=127.0.0.1:34115` the app serves its interface to a browser
instead of opening a window, with the same Go methods behind it (loopback only, and
every call needs a token only the served page has). `EXTRABLOCKER_FRONTEND=app/frontend`
serves the interface from disk while editing it.

## Reading the schedule

Select a day on the overview to see its scheduled intervals in time order. Select
an interval to open the corresponding list's schedule. Inspecting a day leaves the
clock and policy unchanged. The chart shows scheduled times even for paused lists.

A website lookup checks the policy locally. It also shows the next change within
the coming week, accounting for overlapping lists, exceptions and pauses. This
forecast is hidden while a simulated clock is selected.

While browsing a list, use Command F on Mac or Control F on other systems to
focus the block search. Add Shift for exceptions. Show more loads the next batch
of rules. In the schedule editor, Escape cancels a drag. When leaving an edited
schedule or configuration page, Cancel keeps the draft open.

## The resolver

`resolver/` is a small DNS server. A name an active list blocks gets "no such name"
(NXDOMAIN, never cached), everything else is passed on unchanged. It copies the
dnsmasq setup of the Python controller:

- the health name `extra-block-health.invalid` answers 127.0.0.1, so the old checks work
- one-label names and reverse lookups of private addresses are not sent out
- names in a network zone go to the network's own DNS when the policy allows it, for
  printers and other names only the local network knows. None are built in.
  `config.json` names them for one computer (`"resolver": {"networkZones":
  ["office.example.se"]}`), and a reinstall keeps them
- upstream is Cloudflare. If several upstreams are slow, the next one starts after
  0.4 seconds. If none answers, the network's own DNS is the last resort, so a
  network that only allows its own DNS still works. Blocking is decided before
  forwarding, so the fallback never opens a blocked name.

The policy is compiled once a minute into hash sets. A blocked query takes about
0.3 microseconds. A test compares the compiled decision with the core's on the real
export at every minute where a schedule switches (0 differences), and the core is
compared with the Python controller.

## The service

`extrablockerd run` owns the policy, answers on a local socket and checks every change
itself. `config.json` in the service folder picks the engine:

- **go**: the resolver runs inside the service. It must answer its health query
  before the system's DNS is pointed at it, and every original setting is saved
  first. Each minute it points new network services, follows the network's DHCP
  servers and empties the system's DNS cache when a schedule switches. When the
  service stops it gives the DNS back. If the resolver cannot listen (port 53 taken),
  nothing is pointed anywhere and the app and `status` say why.
- **controller** (macOS): the policy goes to the Python controller with
  `extra-block import`, as before.

Without a `config.json`, a Mac with the Python controller uses the controller and
everything else uses go. The installer writes go.

How the system's DNS is pointed:

- **macOS**: networksetup per network service, exactly like the controller, with the
  saved settings in the controller's own file
  (`/Library/Application Support/ExtraBlock/original-system-settings.json`, same
  format). `sudo extra-block stop` and `sudo extrablocker stop` can each undo the other.
  That is why the file keeps the earlier name's folder, as does
  `unrestored-dns-settings.json` beside it.
- **Linux**: nftables sends every DNS packet from accounts other than root to the
  resolver. Nothing in systemd-resolved, NetworkManager or resolv.conf is edited, so
  undoing is deleting the table.
- **Windows**: the DNS servers of each connected adapter, saved first, through
  PowerShell. The service runs as a scheduled task as SYSTEM at start.

## Install

```bash
sh dist/install.sh --plan
```

Shows exactly what would happen and changes nothing. Without `--plan` it asks for an
administrator (sudo) and then asks once more before doing anything. On an account
that is not an administrator: `su <admin> -c 'sudo sh dist/install.sh'`.

The script checks both programs against `SHA256SUMS` and refuses a download without
it, then runs `extrablocker install`. With no programs beside it, or when it comes
through a pipe, it fetches the latest release from GitHub instead (`EXTRABLOCKER_URL`
points it somewhere else). The website shows this line with the language of its page
at the end, here German:

```bash
curl -fsSL https://raw.githubusercontent.com/3h4/extrablocker/main/install.sh | sh -s -- --lang de
```

The script speaks the language `--lang` names, otherwise `EXTRABLOCKER_LANG`, otherwise
the computer's, otherwise English, and passes it on to `extrablocker install`. Without
`-s -- --lang de` the line works as before.

It fetches `SHA256SUMS` first and then the package for the computer, which must match
it. On a Mac that is the installer package, run with `installer` after one question
(`--no-santa` leaves Santa out, `--plan` stops after the check). An account that is
not an administrator is asked for an administrator's name and then the password,
which are checked before anything is fetched, and `osascript` runs `installer` as
root with them. The password only passes through pipes, never a file or a command
line. A file fetched with curl is not marked as downloaded, so macOS does not stop
the unsigned package. On
Linux the archive is unpacked and installed as from a folder. On Windows,
`install.ps1` does the same with the zip, also as
`irm https://raw.githubusercontent.com/3h4/extrablocker/main/install.ps1 | iex`, and
with a language the way the website shows it:
`iex "& { $(irm https://raw.githubusercontent.com/3h4/extrablocker/main/install.ps1) } -Lang de"`.

The macOS package and the Windows folder run the same thing. `extrablocker install` on a Mac:

1. refuses if `/usr/local/bin` could be changed by anyone but an administrator
2. copies `extrablocker` and `extrablockerd` there, and the app to `/Applications`
3. writes `config.json` (engine go, keeping the network zones of an earlier one) and
   a policy if there is none: the Python controller's imported export plus the
   domains added by hand since, so nothing that was blocked becomes open
   With nothing to import it is the list "Addictive sites" (`core.DefaultList`): the
   big video and social feeds, blocked all week except Sunday 15:00 to 17:00
4. stops the Python version (`extra-block stop`, which gives the DNS back) and turns
   its launchd jobs off at start, since only one resolver can have port 53
5. writes and starts the launchd job `se.extrablocker.appd`, and waits for it to answer
6. installs Santa when the folder it installs from has the pinned Santa package
   (`dist/` has it), the Mac has macOS 14 or later and no Santa or an older one. It
   checks the checksum and North Pole Security's signature first and runs
   `installer`. A failure here leaves the rest alone. `--no-santa` skips it
7. writes the profile that turns off secure DNS in the browsers and opens it for the
   person at the screen to approve (macOS allows nothing else without MDM)

On Windows the desktop app is `Extra Blocker.exe` and the command is `extrablocker.exe`.
The installer adds the app to the Start menu and sets the browser and Windows
DoH policy in the registry. On Linux it writes policy files for Chrome, Chromium,
Edge, Brave and Firefox, and leaves a policy file that is already there alone.
`--no-browser-policy` skips the browsers.

`--engine controller` keeps the Python version in charge instead. `--root <folder>`
carries the whole installation out inside a folder, without running a single command,
for review. `sudo extrablocker uninstall` gives the DNS back, removes the programs and
turns the Python version back on (the policy stays unless `--purge`).

## Recovery

```bash
sudo extrablocker stop
```

Stops the service, gives every network service its DNS back (automatic DNS for any
that still points at Extra Blocker without a record), stops the Python version too if
it is installed, empties the firewall anchor if there is one, removes the Santa rules
Extra Blocker added (so the apps can start again), empties the DNS cache and only then
reports what is broken. A Santa that does not answer is given up on after the first
failed rule, and the rules left stay recorded for the service. It needs no network and no working
installation. It lasts until the next restart. `sudo extrablockerd stop` does the same.
The report is put in words only after the DNS is back, in the language of the person
who ran sudo.

## The padlock

Free: adding a concrete domain or an app, creating a list, renaming. Needs the
padlock: removing anything, any exception change, any schedule change, deleting a
list, and broad rules (`*` or a whole top-level domain).

In the terminal menu, Schedule… on a list shows its week and adds, changes or removes
one time at a time, written as in the text file (`mon-fri 09:00-17:00`,
`every day 21:30-05:30`).

With the service the padlock is an unlock file that only an administrator can write:
`sudo extrablocker unlock` writes it for 15 minutes, and the app's padlock asks the
system for an administrator to run that same command. The service trusts the file
only when root owns it and nobody else can write it or its folder, and never for
longer than 15 minutes. Anyone may lock again. In development mode with a policy
file the padlock is simulated, and the dev service trusts an unlock file owned by
the person running it. Nothing is blocked there, so the app asks for an administrator in its
own dialog, which takes any name and password, even none, and keeps neither. The
firewall's Install button asks the same way and installs nothing.

## DNS protection

```bash
dist/extrablocker protect plan --write /tmp/extrablocker-plan
```

- **Browser policy** (ready): turns off and locks secure DNS in Chrome, Edge, Brave
  and Firefox, and Windows' own DoH.
- **Firewall**: only the resolver (root, or nobody for the Python version's dnsmasq)
  may send DNS out, and the big DoH services are refused on 443 and 853.
  `extrablocker stop` empties it. Ready on a Mac since a trial on 2026-12-14, where
  `sudo extrablocker protect apply --firewall` installs it and loads it at every start.
  The app's Install button on DNS protection runs the same command through the
  administrator dialog. It makes the trial's checks first (installed, every network
  service asks Extra Blocker, the resolver answers and reaches the internet, pf has no
  rules of its own) and changes nothing if one fails. With the rules loaded it checks
  DNS again and takes everything away at once if DNS no longer works.
  On Linux and Windows it is not ready and `apply` refuses it until a trial has run on
  a real computer, see below.

### Trying the firewall

```bash
su <admin> -c 'sudo /usr/local/bin/extrablocker protect try firewall'
```

- **First:** Extra Blocker must be installed and protecting (`extrablocker status`
  says Protecting). The trial refuses otherwise: the Python version's `extra-block stop`
  does not empty the anchor, and a network service that does not ask Extra Blocker
  would lose its DNS.
- **What it does:** it checks without changing anything that the resolver answers,
  that every network service asks it, that a fresh name gets an answer from the
  internet, that ordinary programs get answers and that pf has no rules of its own
  that loading would replace. Then it starts the launchd job
  `se.extrablocker.firewall-try` and only after that loads the plan's anchor. The job
  empties the anchor at the deadline (5 minutes to the next whole minute,
  `--minutes` up to 60) with the system's own tools, also when the terminal is
  closed, and removes itself and the trial's files. With the rules loaded the checks
  run again, and if one fails the anchor is emptied at once. A trial installs nothing
  and does not mark the plan ready.
- **Seeing that it works:** the trial says whether an ordinary program still reaches
  1.1.1.1 on port 53 and 443. By hand, as an ordinary user without sudo, since root
  is let through: `dig example.com` answers, `dig +tcp @1.1.1.1 example.com` and
  `nc -z -G 3 1.1.1.1 443` are refused at once, and web pages open. A plain
  `dig @1.1.1.1 example.com` goes over UDP and waits for its timeout instead.
  `extrablocker protect` says "on trial right now" meanwhile.
- **Ending it:** Enter, Ctrl-C or closing the terminal, or
  `sudo extrablocker protect try end` from another one.
- **With DNS completely dead:** `sudo /sbin/pfctl -a se.extrablocker -F all` needs
  nothing but pf, and `sudo extrablocker stop` works too. A restart also clears the
  rules. Never the Python version's `extra-block stop` during a trial: it gives the
  network services their own DNS back, which the rules then stop.

## Languages

Everything a person reads speaks 15 languages, with English as the default and as
the fallback text by text: the app, the command, the installer's plan, DNS
protection, the firewall trial, the recovery report, the text file's comments and
errors, the Cold Turkey import, the service's notifications, `install.sh`,
`install.ps1` and the Mac package's pages. English and Swedish are written by hand,
the other 13 by machine.

`locale/lang/` is the base every package shares: the languages, which one the
computer asks for (`EXTRABLOCKER_LANG` first, and on a Mac under sudo the language of
the person who ran sudo), CLDR's plural forms, filling in `{name}`, and the shared
texts, one JSON file per language. It imports nothing of Extra Blocker's, so `core`,
`protect`, `install`, `service` and `store` print in the program's language. The
command and the app choose it once with `locale.Use`, and it is English until then.
`locale/` adds the words both programs show (`locale/say.go`). Each program keeps the
rest of its texts itself, `app/frontend/lang/` and `cmd/extrablocker/lang/`.
`extrablocker --lang de` chooses another language for one command.
The app's picker at the bottom left of Overview chooses one for the app and keeps it
(see The app).

- **The text file** writes its keys and its days in English (`mon-fri 09:00-17:00`,
  `every day`, `weekdays`, `weekends`) in every language, and its comments in the
  person's language. Swedish day names (`mån-fre`, `varje dag`), which older files
  have, are still read. The menu writes times the same way. The DNS services list is
  called "DNS services" in the file, and its earlier Swedish name is renamed when a
  policy is read. For `type: dns`, the color is internal and an omitted schedule
  means every minute of the week. Older files with a color and schedule still load.
  Explicit partial or empty schedules remain visible to preserve their coverage.
  Empty exceptions and apps sections are omitted for DNS lists.
- **The recovery report** is put in words after the DNS is back, so finding the
  language never holds recovery up.
- **The service's notifications** about closed apps are in the language of the
  person they are for, read from that person's own settings.
- **`install.sh` and `install.ps1`** carry their own texts, since nothing else of
  Extra Blocker is on the computer when they run. `--lang` (`-Lang`) chooses, then
  `EXTRABLOCKER_LANG`, then the system's language, then English, and the choice is passed
  on to `extrablocker install`. The website's install lines end with the page's
  language.
- **The Mac package** has its pages and its choices' texts in
  `packaging/macos/resources/<language>.lproj`, so Installer shows the person's
  language, and English otherwise.

English only: what the root service reports about itself (its status problems and
its log), the technical errors underneath (DNS settings, the resolver, Santa's
checks), the comments in the files the installer writes, `INSTALL.txt` in the Windows
and Linux packages, and the profile's name in System Settings, "Extra Blocker: secure
DNS off", which the app's guide names as it is.

## The app

A light sidebar with Overview, DNS protection, Configuration file, the lists and "New
list". No accent colour: buttons and tabs are black (light when dark), and colour means something,
the lists' own colours, red for blocking and green for open. While changes are
locked, the red "blocking now" marks in the sidebar pulse slowly. The header with the
title, the status, the tabs and the padlock stays at the top.

- **Websites:** each list has one field that searches it and adds what was typed
  (Block, Add). The hint stays quiet while the text matches rules, says
  "Already in the list." for an exact match, and checks the domain only when nothing
  matches. While locked an exception cannot be added, but the field still searches.
  Enter adds like the button, once even if held. The heading counts the matches,
  long lists draw 250 rules at a time with "Show more", and each list scrolls on its own.
- **Apps:** "In the list" (closed and unable to start while the list is active) and
  "Add", where Add has two sources. "On this computer"
  is the installed apps with their icons (Apple's own apps get a `platform:` rule,
  which survives updates). "From Homebrew" is Homebrew's list, most installed first,
  without the apps already on the computer. Adding one downloads it, checks
  Homebrew's checksum when there is one, opens it read only (dmg, zip, tar or pkg),
  reads the signature and the icon and throws the file away: nothing is installed.
  The list is fetched at most once a day and kept in `~/Library/Caches/ExtraBlocker`.
  When Santa is missing, or installed but waiting for approval, the tab says so,
  and in the second case has a button that opens System Settings.
- **Schedule:** a week capped in height and, beside it, the same schedule as a list of
  times. In the week, drag on free time to add a block, drag a block's top or bottom
  edge to change it, drag its middle to move it (also to another day), and its cross
  removes it, in quarter hours. "Now" is a line with a dot and the time on the axis.
  In the list, days and times are set to the minute, or "All day", and
  Weekdays, Weekends or Every day sets several days at once. Both change one draft, and
  parts nobody touched keep their exact minutes. Undo and Redo (Cmd/Ctrl Z, with
  Shift to redo) step through the last 50 edits, and the week's total shows before and
  after the edit. A draft survives the padlock closing, and saving checks first that
  nobody saved a newer schedule in between.
- **Pause:** a switch beside a list's name, in both layouts. Turning a list on is always
  allowed. Pausing needs the padlock and lasts an hour or until 06:00, and then the
  list turns itself on. "Turn off" keeps it off until someone turns it on. The resolver, Santa
  and closing apps all leave a paused list out (`core.WithoutPaused`), the DNS services list cannot be paused, and a Cold
  Turkey import gives lists without a pause.
- **Simulate:** at the top right beside the padlock, only while unlocked, since it
  is for working on schedules: it only changes what the app shows,
  a note says that blocking follows the real clock, and locking goes back to now.
- **Language** is available on every page below the sidebar status. The button
  shows a globe and the current language code, such as SV. The translation note
  stays on Overview. The menu opens above the button and offers the computer's language first, which is the default
  and follows the system, and then the 15 languages by their own names, in the
  website's order. A choice changes every text at once, right to left for Arabic and
  Urdu, and an edited schedule or configuration file stays as it is. A chosen
  language keeps the computer's region, so the clock and the first day of the week
  stay the same. Like the appearance, the window keeps the choice (`localStorage`)
  and Go follows it with what it writes and the View menu. Wails' own menus (the app
  menu and Edit) stay in English, and the About box in the computer's language.
- **Not installed:** without the service the app shows only the line that installs
  Extra Blocker, for Terminal or PowerShell, with a button that copies it. Once the
  service runs the app finds it by itself.
- **DNS protection:** the protections and their state. Only the person can install the
  browser profile on a Mac, so while it is missing its row has Install. That opens
  a guide built like the permission guides in other Mac apps: it says why, hands the
  profile to macOS and opens System Settings where it waits
  (`x-apple.systempreferences:com.apple.Profiles-Settings.extension`, which Apple does
  not document, so the guide also names the place), lists the clicks that are left
  and notices by itself when the profile is in. A protection whose plan is not ready
  says "not on yet", since there is nothing to fix. The documentation on the website
  explains the three layers under "How the protection works", and
  `extrablocker protect plan` shows the technical plan.
- **Responsive:** narrower windows get a narrower sidebar, long list names wrap
  instead of being cut, and below about 860 pixels the two lists stack, the page
  scrolls and each list keeps its own scroll. The title keeps clear of the buttons at
  the top right, and when that leaves it too little room, Simulate shows only its
  clock and the padlock leaves out its minutes.

View (Ctrl/Cmd 1 and 2) switches to a fixed sidebar with the lists as chips. View also
chooses the appearance: light, dark or the same as the system. The dark theme is a
deep night blue with the logo's green turned to mint, and the lists' own colours
lifted a little so they still stand out. Like the layout, the choice is kept by the
window (`localStorage`), and `theme.go` follows it with the check in the menu, the
window's background and, on Windows, the title bar.

## Santa

Santa is North Pole Security's binary authorization system for macOS. Extra Blocker
uses it for one thing: apps in a list that is active cannot start. The Mac package
carries one pinned release, now 2026.10, which needs macOS 14 or later.

- **Which file.** `santa/santa.txt` has the version, the address on North Pole's
  GitHub releases, the size, the SHA-256 and North Pole's team ID (`ZMCG7MLDV9`).
  build.sh refuses a file that does not match, or that `pkgutil --check-signature`
  does not show as signed by a Developer ID Installer certificate of that team. It
  also reports the notarization. The installer checks the same, compiled in.
- **How it is installed.** In the Mac package Santa is its own choice: the component
  inside North Pole's package, with its payload and scripts unchanged (build.sh
  compares them), installed by Installer like the rest. Starting `installer` from
  Extra Blocker's postinstall would start one installation inside another. The outer
  package loses North Pole's signature, the programs inside keep theirs. The choice
  is on by default where Santa fits, can be turned off under Customize, and cannot be
  chosen on macOS older than 14 or over the same or a newer Santa. Checked with
  `installer -showChoicesXML`, which shows the choices without installing.
- **What the person approves once.** The system extension (macOS 14: System
  Settings, Privacy & Security, Allow. macOS 15 and later: General, Login Items &
  Extensions, Endpoint Security Extensions) and Full Disk Access for
  `com.northpolesec.santa.daemon`. Without device management no installer can do
  this. Until then the service keeps its rules waiting and tries every minute.
- **What Extra Blocker does with it.** Only block rules, for the apps of the lists that
  are active now (signing ID, team ID and Apple's `platform:` rules). Path and
  unsigned apps cannot be Santa rules and are skipped. Santa starts in Monitor mode,
  where block rules still apply. Extra Blocker never changes the mode: Lockdown would
  stop every app without an allow rule. Santa only stops new starts, so the service
  closes the apps that are already running (see Closing apps).
- **Stop and uninstall.** `sudo extrablocker stop` removes Extra Blocker's Santa rules.
  `sudo extrablocker uninstall` does the same and leaves Santa installed, since it is a
  program of its own. North Pole's documentation describes no uninstall command, so
  removing Santa itself is left to North Pole's own instructions.
- **Never blocked.** Terminal, System Settings and Activity Monitor are never Santa
  rules: they are how a person gets the computer back. The app refuses to add them,
  and one that comes in through the text file is shown as never blocked.
- **A newer Santa.** Change every line of `santa/santa.txt`, run `./build.sh`, and
  read the new package before trusting it: `pkgutil --expand` it and look at its
  Distribution, PackageInfo and scripts, and check `LSMinimumSystemVersion` in
  Santa.app and its system extensions. build.sh refuses a package with more than one
  component or another identifier.

## Closing apps

Once a minute the service (macOS) looks at the running programs if a list with apps
is active, and closes the ones the list blocks: SIGTERM first, SIGKILL ten seconds
later if the same program is still there. The person gets a notification saying what
was closed and until when the list lasts, at most once per app every ten minutes.
Five minutes before a list with apps starts, a notification names the apps of it
that are running, so there is time to save. With Santa running the apps cannot start
again. Without Santa they are closed again within a minute. Santa's own way to close
running programs needs a sync server of the newer kind, so Extra Blocker does this
itself (`apps/`).

- **What matches.** Signed apps by their code signature, read from the program file
  the way Santa reads it (signing identifier and team, every program of a team, or
  one of Apple's own by identifier). Unsigned and path apps by where the program file
  lies, never wider than the rule's folder. The signature reader agrees with
  `codesign` for every app on this Mac.
- **What is never touched.** Programs of root and the system's own users, programs
  under `/System`, `/usr`, `/bin`, `/sbin` and `/Library/Apple` (Finder, the Dock,
  loginwindow and their helpers), except Apple's apps in `/System/Applications` and
  Safari. Never Terminal, System Settings or Activity Monitor, never loginwindow,
  Finder, the Dock or WindowServer, never Santa or Extra Blocker itself.
- **What it costs.** Nothing while no active list has apps: the running programs are
  not even listed. Otherwise one `ps` a minute and each program file's signature read
  once per version.
- **Unsaved work.** SIGTERM ends most apps at once, without asking to save. Apps that
  save on their own lose little. The warning five minutes ahead is the way to save
  the rest.
- **Not in development mode**, and not on Linux or Windows. `sudo extrablocker stop`
  stops the service, so closing stops too.
- **CrossOver.** A game in CrossOver runs as Wine from inside CrossOver, not from the
  wrapper app, so a path rule for the wrapper only closes what runs from the wrapper.

## Rules for changes

Correct code does not make a policy survivable. These rules follow from the two goals
and are easy to break by accident.

- **The Cold Turkey export is the source of truth.** Anything that keeps policy
  outside it must be cleared by `import`, or it drifts.
- **Never widen a rule.** A URL path or a keyword must not become a block of a whole
  domain. Report what cannot be translated instead of approximating it.
- **Adding a block stays unprivileged, removing stays privileged.** Friction belongs
  on undoing, not on committing.
- **Recovery does not depend on a healthy installation.** `stop` gives the DNS back
  first, reports damage afterwards and works with DNS completely dead.
- **System DNS is never pointed at the resolver before it has answered a health
  query**, and the original settings of every network service are saved first.
- **The daily account cannot change anything that runs as root.**
- **Text that people read** (the app, the command, the installers, the website) has
  no semicolons, no dashes and no needless capitals.
- **This README is the recovery reference** and must stay accurate.
- **The website** is written from `docs/i18n/` by `node docs/i18n/build.js`, and
  `--check` must pass. Its install lines follow `install.sh` and `install.ps1`, its
  front page stays short with the details in `documentation.html`, and it does not
  name Cold Turkey.
  The four screenshots in `docs/images/app/` for each language use the app in dark
  mode at 1080 × 660 and 3× resolution, with example lists at 01:20 on Tuesday.
  Use the preview with sample data only. Check that enlarged images stay dark.
  The English schedule also appears above.

Before an import, read the export without importing it and check what it does to
essential services at a normal working hour and at night. `extrablocker import` shows
the lists and asks before it replaces anything, and `extrablocker demo --from
<file.ctbbl>` puts them in development mode, where nothing is blocked. This check has
caught real problems that no test could.

## Tests

```bash
go test ./...
(cd app && go test -count=1)
node docs/i18n/build.js --check
```

With an older Mac SDK that lacks `SecTrustCopyCertificateChain`, use the linker
flags from `build.sh` for the desktop tests on a Mac that has the symbol at runtime.

```bash
(cd app && CGO_LDFLAGS="-framework UniformTypeIdentifiers -Wl,-U,_SecTrustCopyCertificateChain" go test -count=1)
```

Tests that need the personal export skip when it is absent. The suite includes the real `extrablockerd` in dev mode, the real
`extrablocker` against it, dig as an independent client, the padlock (refused while
locked, refused with an unlock file others can write, allowed while unlocked), and
the real export through the service compared with the core. The app has its own
tests (`cd app && go test`: real app icons, and every list of the real export through
the week editor unchanged to the minute) and, when Node is available, the interface
suite with a disposable sample policy
(every page in both layouts, locked and unlocked, the header fixed, the week drawable
only when unlocked, and the language picker: right to left, and the choice kept when
the window opens again). The `protect` tests run whole firewall trials on a pretend Mac,
where pfctl, launchctl and sysctl are scripts that keep their state in files, and
the launchd job's script with the real sh. The `santa` tests check the pin, the
signature reading and, when build.sh has downloaded it, the real Santa package. The
`apps` tests compare the signature reader with `codesign` for every app on this Mac,
check what is closed and what never is, and close a real program the test starts
itself.

## Publishing

1. `sh build.sh` builds and tests everything and leaves the four packages and
   `SHA256SUMS` in `dist/release`.
2. `gh release create v0.1.0 dist/release/*` publishes them. The install lines always
   take the latest release and find its packages through `SHA256SUMS`, so that name
   must stay the same.
3. GitHub Pages serves the website in `docs/` (Settings, Pages, branch `main`, folder
   `/docs`): a short front page and `documentation.html` with the details, in 15 languages
   built by `node docs/i18n/build.js` from `docs/i18n/`. Their
   install lines must match `install.sh` and `install.ps1`.

The landing page renders Earth from `docs/earth/`. The scroll positions of the
opening chapter and the night section set sunrise and sunset. The framed Sun follows
an illustrative early November arc. Cloud motion and star rotation are intentionally
slowed. A static image covers loading and browsers without WebGL. On reload the
page can reuse a frame stored in the same tab. No location request is made.

The Earth textures use NASA [Blue Marble](https://assets.science.nasa.gov/content/dam/science/esd/eo/images/bmng/bmng-topography/july/world.topo.200407.3x21600x10800.jpg),
[Black Marble](https://assets.science.nasa.gov/content/dam/science/esd/eo/images/imagerecords/144000/144898/BlackMarble_2016_3km.jpg)
and [cloud imagery](https://assets.science.nasa.gov/content/dam/science/esd/eo/content-feature/bluemarble/images/cloud_combined_2048.jpg).
The star positions come from [Olaf Frohn’s D3 Celestial catalog](https://github.com/ofrohn/d3-celestial/blob/master/data/stars.8.json).
Each record in `stars.bin` contains four little endian floats for right ascension,
declination, magnitude and color index.

The lights use [Natural Earth populated places](https://www.naturalearthdata.com/downloads/10m-cultural-vectors/10m-populated-places/)
to group nearby lights and estimate local switching times. These are illustrative
times. To regenerate the timing table run `python3 tools/city-lights.py ne_10m_populated_places_simple.geojson`
with NumPy and Pillow. Use the same November declination as the renderer.
The website shares `docs/images/social.jpg` with localized descriptions. The
repository preview uses `docs/images/github.jpg` in GitHub Settings.

The packages are not signed. An Apple Developer ID and a Windows certificate cost
money, so the install lines fetch with curl and PowerShell instead, and the website
explains how to open the packages by hand.

## License

MIT, see `LICENSE`. The macOS package includes Santa from North Pole Security,
unchanged and under its own license, Apache 2.0, which is inside Santa.app.

## Not done yet

- Running on a real Linux machine and a real Windows machine. Everything for them is
  built and unit tested here, and the Windows app is a real Windows program, but none
  of it has run there.
- A real Windows service instead of a scheduled task, so stopping it gives the DNS
  back on its own.
- Turning on the firewall on this Mac. It passed its trial on 2026-12-14.
- Installing and approving Santa on a real Mac. Its package has been checked (checksum,
  signature, the choices `installer` offers), but it has not run.
- Closing apps as root on a real installation, and seeing the notifications from
  the service (the closing itself is tested on this Mac with a real program, as the
  person running the tests).
