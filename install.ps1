# Extra Blocker: install on Windows.
#
#   irm https://raw.githubusercontent.com/3h4/extrablocker/main/install.ps1 | iex
#                         fetches the latest version from GitHub
#   iex "& { $(irm https://raw.githubusercontent.com/3h4/extrablocker/main/install.ps1) } -Lang de"
#                         the same, speaking German (the website adds the language of
#                         its page)
#   powershell -ExecutionPolicy Bypass -File install.ps1
#                         the programs beside the script, otherwise the latest version
#   powershell -ExecutionPolicy Bypass -File install.ps1 -From FOLDER
#                         the programs in FOLDER
#   $env:EXTRABLOCKER_URL = 'https://...'
#                         fetches from another address with SHA256SUMS and the packages
#
# From the internet it fetches SHA256SUMS first and then the archive for Windows,
# which must match it and is unpacked. The programs are checked against SHA256SUMS
# and installed with "extrablocker install" as an administrator. It shows what will
# happen and asks before anything changes. Not tried on a real Windows computer yet.
#
# -Lang is the language to speak (en zh hi es fr ar bn pt ru ur id de ja tr sv).
# Without it EXTRABLOCKER_LANG, then Windows' own language, then English. It is passed
# on to "extrablocker install". The texts are in this file, since nothing else of
# Extra Blocker is on the computer yet when it runs.
param([string]$From = $PSScriptRoot, [switch]$Plan, [string]$Lang = '')
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
# Windows PowerShell 5.1 does not always offer TLS 1.2, which GitHub requires.
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
$ReleaseUrl = 'https://github.com/3h4/extrablocker/releases/latest/download'

# The texts, one table per language.
$Texts = @{
    en = @{ # English
        only64 = 'Only 64-bit Windows is supported.'
        fetchFrom = 'Fetching Extra Blocker from {0}'
        noPackageWin = 'SHA256SUMS at {0} has no package for Windows'
        fetching = 'Fetching {0}'
        badSum = '{0} does not match SHA256SUMS, stopping.'
        sumOK = '{0} matches SHA256SUMS.'
        notFoundWin = 'Cannot find extrablocker.exe and extrablockerd.exe in {0}'
        wrongSum = 'Wrong checksum for {0}'
        sumsLack = 'SHA256SUMS lacks {0}'
        sumsOK = 'The checksums match.'
        noSumsFile = 'The package from {0} has no SHA256SUMS, stopping.'
        unchecked = 'Note: no SHA256SUMS in {0}, the programs are not checked.'
        needAdminWin = 'The installation needs an administrator. Windows asks.'
    }
    zh = @{ # Chinese
        only64 = '只支持 64 位 Windows。'
        fetchFrom = '正在从 {0} 下载 Extra Blocker'
        noPackageWin = '{0} 上的 SHA256SUMS 中没有适用于 Windows 的软件包'
        fetching = '正在下载 {0}'
        badSum = '{0} 与 SHA256SUMS 不符，已停止。'
        sumOK = '{0} 与 SHA256SUMS 相符。'
        notFoundWin = '在 {0} 中找不到 extrablocker.exe 和 extrablockerd.exe'
        wrongSum = '{0} 的校验和不对'
        sumsLack = 'SHA256SUMS 中缺少 {0}'
        sumsOK = '校验和相符。'
        noSumsFile = '来自 {0} 的软件包没有 SHA256SUMS，已停止。'
        unchecked = '注意：{0} 中没有 SHA256SUMS，不会检查这些程序。'
        needAdminWin = '安装需要管理员。Windows 会询问。'
    }
    hi = @{ # Hindi
        only64 = 'सिर्फ़ 64-बिट Windows समर्थित है।'
        fetchFrom = '{0} से Extra Blocker डाउनलोड हो रहा है'
        noPackageWin = '{0} पर SHA256SUMS में Windows के लिए कोई पैकेज नहीं है'
        fetching = '{0} डाउनलोड हो रहा है'
        badSum = '{0} SHA256SUMS से मेल नहीं खाता, रोका जा रहा है।'
        sumOK = '{0} SHA256SUMS से मेल खाता है।'
        notFoundWin = '{0} में extrablocker.exe और extrablockerd.exe नहीं मिले'
        wrongSum = '{0} का चेकसम ग़लत है'
        sumsLack = 'SHA256SUMS में {0} नहीं है'
        sumsOK = 'चेकसम मेल खाते हैं।'
        noSumsFile = '{0} से आए पैकेज में SHA256SUMS नहीं है, रोका जा रहा है।'
        unchecked = 'ध्यान दें: {0} में SHA256SUMS नहीं है, प्रोग्राम जाँचे नहीं जाते।'
        needAdminWin = 'इंस्टॉलेशन के लिए एडमिनिस्ट्रेटर चाहिए। Windows पूछेगा।'
    }
    es = @{ # Spanish
        only64 = 'Solo se admite Windows de 64 bits.'
        fetchFrom = 'Descargando Extra Blocker de {0}'
        noPackageWin = 'SHA256SUMS en {0} no tiene paquete para Windows'
        fetching = 'Descargando {0}'
        badSum = '{0} no coincide con SHA256SUMS, se detiene.'
        sumOK = '{0} coincide con SHA256SUMS.'
        notFoundWin = 'No se encuentran extrablocker.exe y extrablockerd.exe en {0}'
        wrongSum = 'Suma de verificación incorrecta para {0}'
        sumsLack = 'A SHA256SUMS le falta {0}'
        sumsOK = 'Las sumas de verificación coinciden.'
        noSumsFile = 'El paquete de {0} no tiene SHA256SUMS, se detiene.'
        unchecked = 'Nota: no hay SHA256SUMS en {0}, los programas no se comprueban.'
        needAdminWin = 'La instalación necesita un administrador. Windows lo pide.'
    }
    fr = @{ # French
        only64 = 'Seul Windows 64 bits est pris en charge.'
        fetchFrom = 'Téléchargement d’Extra Blocker depuis {0}'
        noPackageWin = 'SHA256SUMS sur {0} n’a pas de paquet pour Windows'
        fetching = 'Téléchargement de {0}'
        badSum = '{0} ne correspond pas à SHA256SUMS, arrêt.'
        sumOK = '{0} correspond à SHA256SUMS.'
        notFoundWin = 'extrablocker.exe et extrablockerd.exe sont introuvables dans {0}'
        wrongSum = 'Mauvaise somme de contrôle pour {0}'
        sumsLack = 'Il manque {0} dans SHA256SUMS'
        sumsOK = 'Les sommes de contrôle correspondent.'
        noSumsFile = 'Le paquet de {0} n’a pas de SHA256SUMS, arrêt.'
        unchecked = 'Remarque : pas de SHA256SUMS dans {0}, les programmes ne sont pas vérifiés.'
        needAdminWin = 'L’installation demande un administrateur. Windows le demande.'
    }
    ar = @{ # Arabic
        only64 = 'Windows بنظام 64 بت فقط مدعوم.'
        fetchFrom = 'يجري تنزيل Extra Blocker من {0}'
        noPackageWin = 'لا يحتوي SHA256SUMS في {0} على حزمة لـ Windows'
        fetching = 'يجري تنزيل {0}'
        badSum = '{0} لا يطابق SHA256SUMS، يجري الإيقاف.'
        sumOK = '{0} يطابق SHA256SUMS.'
        notFoundWin = 'تعذّر العثور على extrablocker.exe وextrablockerd.exe في {0}'
        wrongSum = 'مجموع اختباري خاطئ لـ {0}'
        sumsLack = 'ينقص SHA256SUMS ما يلي: {0}'
        sumsOK = 'المجاميع الاختبارية مطابقة.'
        noSumsFile = 'الحزمة القادمة من {0} بلا SHA256SUMS، يجري الإيقاف.'
        unchecked = 'ملاحظة: لا يوجد SHA256SUMS في {0}، فلن تُفحص البرامج.'
        needAdminWin = 'يحتاج التثبيت إلى مسؤول. سيسأل Windows.'
    }
    bn = @{ # Bengali
        only64 = 'শুধু 64-বিট Windows সমর্থিত।'
        fetchFrom = '{0} থেকে Extra Blocker ডাউনলোড হচ্ছে'
        noPackageWin = '{0} এর SHA256SUMS এ Windows এর জন্য কোনো প্যাকেজ নেই'
        fetching = '{0} ডাউনলোড হচ্ছে'
        badSum = '{0} SHA256SUMS এর সঙ্গে মেলে না, থামানো হচ্ছে।'
        sumOK = '{0} SHA256SUMS এর সঙ্গে মেলে।'
        notFoundWin = '{0} এ extrablocker.exe আর extrablockerd.exe পাওয়া যাচ্ছে না'
        wrongSum = '{0} এর চেকসাম ভুল'
        sumsLack = 'SHA256SUMS এ {0} নেই'
        sumsOK = 'চেকসাম মেলে।'
        noSumsFile = '{0} থেকে আসা প্যাকেজে SHA256SUMS নেই, থামানো হচ্ছে।'
        unchecked = 'লক্ষ্য করুন: {0} এ SHA256SUMS নেই, প্রোগ্রামগুলো যাচাই হয় না।'
        needAdminWin = 'ইনস্টলেশনে অ্যাডমিনিস্ট্রেটর লাগে। Windows জিজ্ঞাসা করবে।'
    }
    pt = @{ # Portuguese
        only64 = 'Só o Windows de 64 bits é suportado.'
        fetchFrom = 'Baixando o Extra Blocker de {0}'
        noPackageWin = 'SHA256SUMS em {0} não tem pacote para Windows'
        fetching = 'Baixando {0}'
        badSum = '{0} não confere com SHA256SUMS, parando.'
        sumOK = '{0} confere com SHA256SUMS.'
        notFoundWin = 'Não foi possível encontrar extrablocker.exe e extrablockerd.exe em {0}'
        wrongSum = 'Soma de verificação errada para {0}'
        sumsLack = 'Falta {0} no SHA256SUMS'
        sumsOK = 'As somas de verificação conferem.'
        noSumsFile = 'O pacote de {0} não tem SHA256SUMS, parando.'
        unchecked = 'Observação: não há SHA256SUMS em {0}, os programas não são verificados.'
        needAdminWin = 'A instalação precisa de um administrador. O Windows pergunta.'
    }
    ru = @{ # Russian
        only64 = 'Поддерживается только 64-битная Windows.'
        fetchFrom = 'Загрузка Extra Blocker с {0}'
        noPackageWin = 'В SHA256SUMS на {0} нет пакета для Windows'
        fetching = 'Загрузка {0}'
        badSum = '{0} не совпадает с SHA256SUMS, остановка.'
        sumOK = '{0} совпадает с SHA256SUMS.'
        notFoundWin = 'Не удаётся найти extrablocker.exe и extrablockerd.exe в {0}'
        wrongSum = 'Неверная контрольная сумма для {0}'
        sumsLack = 'В SHA256SUMS нет {0}'
        sumsOK = 'Контрольные суммы совпадают.'
        noSumsFile = 'У пакета с {0} нет SHA256SUMS, остановка.'
        unchecked = 'Примечание: в {0} нет SHA256SUMS, программы не проверяются.'
        needAdminWin = 'Для установки нужен администратор. Windows спросит.'
    }
    ur = @{ # Urdu
        only64 = 'صرف 64 بٹ Windows کی حمایت ہے۔'
        fetchFrom = '{0} سے Extra Blocker ڈاؤن لوڈ ہو رہا ہے'
        noPackageWin = '{0} پر SHA256SUMS میں Windows کے لیے کوئی پیکیج نہیں'
        fetching = '{0} ڈاؤن لوڈ ہو رہا ہے'
        badSum = '{0} SHA256SUMS سے نہیں ملتا، روکا جا رہا ہے۔'
        sumOK = '{0} SHA256SUMS سے ملتا ہے۔'
        notFoundWin = '{0} میں extrablocker.exe اور extrablockerd.exe نہیں ملے'
        wrongSum = '{0} کا چیک سم غلط ہے'
        sumsLack = 'SHA256SUMS میں {0} نہیں ہے'
        sumsOK = 'چیک سم ملتے ہیں۔'
        noSumsFile = '{0} سے آنے والے پیکیج میں SHA256SUMS نہیں، روکا جا رہا ہے۔'
        unchecked = 'نوٹ: {0} میں SHA256SUMS نہیں، پروگرام جانچے نہیں جاتے۔'
        needAdminWin = 'انسٹالیشن کے لیے ایڈمنسٹریٹر چاہیے۔ Windows پوچھے گا۔'
    }
    id = @{ # Indonesian
        only64 = 'Hanya Windows 64-bit yang didukung.'
        fetchFrom = 'Mengunduh Extra Blocker dari {0}'
        noPackageWin = 'SHA256SUMS di {0} tidak punya paket untuk Windows'
        fetching = 'Mengunduh {0}'
        badSum = '{0} tidak cocok dengan SHA256SUMS, berhenti.'
        sumOK = '{0} cocok dengan SHA256SUMS.'
        notFoundWin = 'Tidak menemukan extrablocker.exe dan extrablockerd.exe di {0}'
        wrongSum = 'Checksum salah untuk {0}'
        sumsLack = 'SHA256SUMS tidak memuat {0}'
        sumsOK = 'Checksum cocok.'
        noSumsFile = 'Paket dari {0} tidak punya SHA256SUMS, berhenti.'
        unchecked = 'Catatan: tidak ada SHA256SUMS di {0}, program tidak diperiksa.'
        needAdminWin = 'Pemasangan memerlukan administrator. Windows akan bertanya.'
    }
    de = @{ # German
        only64 = 'Nur 64-Bit-Windows wird unterstützt.'
        fetchFrom = 'Extra Blocker wird von {0} geladen'
        noPackageWin = 'SHA256SUMS bei {0} hat kein Paket für Windows'
        fetching = '{0} wird geladen'
        badSum = '{0} passt nicht zu SHA256SUMS, Abbruch.'
        sumOK = '{0} passt zu SHA256SUMS.'
        notFoundWin = 'extrablocker.exe und extrablockerd.exe sind nicht in {0}'
        wrongSum = 'Falsche Prüfsumme für {0}'
        sumsLack = 'In SHA256SUMS fehlt {0}'
        sumsOK = 'Die Prüfsummen passen.'
        noSumsFile = 'Das Paket von {0} hat keine SHA256SUMS, Abbruch.'
        unchecked = 'Hinweis: keine SHA256SUMS in {0}, die Programme werden nicht geprüft.'
        needAdminWin = 'Die Installation braucht einen Administrator. Windows fragt.'
    }
    ja = @{ # Japanese
        only64 = '64 ビットの Windows だけに対応しています。'
        fetchFrom = '{0} から Extra Blocker をダウンロードしています'
        noPackageWin = '{0} の SHA256SUMS に Windows 用のパッケージがありません'
        fetching = '{0} をダウンロードしています'
        badSum = '{0} は SHA256SUMS と一致しません。中止します。'
        sumOK = '{0} は SHA256SUMS と一致しています。'
        notFoundWin = '{0} に extrablocker.exe と extrablockerd.exe が見つかりません'
        wrongSum = '{0} のチェックサムが違います'
        sumsLack = 'SHA256SUMS に {0} がありません'
        sumsOK = 'チェックサムは一致しています。'
        noSumsFile = '{0} からのパッケージに SHA256SUMS がありません。中止します。'
        unchecked = '注意: {0} に SHA256SUMS がないため、プログラムは確認されません。'
        needAdminWin = 'インストールには管理者が必要です。Windows が尋ねます。'
    }
    tr = @{ # Turkish
        only64 = 'Yalnızca 64 bit Windows desteklenir.'
        fetchFrom = 'Extra Blocker {0} adresinden indiriliyor'
        noPackageWin = '{0} adresindeki SHA256SUMS içinde Windows için paket yok'
        fetching = '{0} indiriliyor'
        badSum = '{0} SHA256SUMS ile uyuşmuyor, durduruluyor.'
        sumOK = '{0} SHA256SUMS ile uyuşuyor.'
        notFoundWin = '{0} içinde extrablocker.exe ve extrablockerd.exe bulunamıyor'
        wrongSum = '{0} için yanlış sağlama toplamı'
        sumsLack = 'SHA256SUMS içinde {0} eksik'
        sumsOK = 'Sağlama toplamları uyuşuyor.'
        noSumsFile = '{0} adresinden gelen pakette SHA256SUMS yok, durduruluyor.'
        unchecked = 'Not: {0} içinde SHA256SUMS yok, programlar denetlenmiyor.'
        needAdminWin = 'Kurulum için yönetici gerekir. Windows soracak.'
    }
    sv = @{ # Swedish
        only64 = 'Bara 64-bitars Windows stöds.'
        fetchFrom = 'Hämtar Extra Blocker från {0}'
        noPackageWin = 'SHA256SUMS hos {0} har inget paket för Windows'
        fetching = 'Hämtar {0}'
        badSum = '{0} stämmer inte med SHA256SUMS, avbryter.'
        sumOK = '{0} stämmer med SHA256SUMS.'
        notFoundWin = 'Hittar inte extrablocker.exe och extrablockerd.exe i {0}'
        wrongSum = 'Fel kontrollsumma för {0}'
        sumsLack = 'SHA256SUMS saknar {0}'
        sumsOK = 'Kontrollsummorna stämmer.'
        noSumsFile = 'Paketet från {0} har ingen SHA256SUMS, avbryter.'
        unchecked = 'Obs: ingen SHA256SUMS i {0}, programmen kontrolleras inte.'
        needAdminWin = 'Installationen kräver en administratör. Windows frågar.'
    }
}

# The language: -Lang, EXTRABLOCKER_LANG, Windows' own, English.
if (-not $Lang) { $Lang = $env:EXTRABLOCKER_LANG }
if (-not $Lang) { $Lang = (Get-UICulture).Name }
$Lang = ($Lang -split '[-_.@]')[0].ToLower()
if (-not $Texts.ContainsKey($Lang)) { $Lang = 'en' }

# Say is a text in the language with {0} and the rest filled in.
function Say([string]$Key) {
    $t = $Texts[$Lang][$Key]
    if (-not $t) { $t = $Texts['en'][$Key] }
    return ($t -f $args)
}

if (-not [Environment]::Is64BitOperatingSystem) { throw (Say 'only64') }
$arch = 'amd64'

function Test-Programs([string]$Dir) {
    if (-not $Dir) { return $false }
    $c = (Test-Path (Join-Path $Dir "extrablocker-windows-$arch.exe")) -or (Test-Path (Join-Path $Dir 'extrablocker.exe'))
    $d = (Test-Path (Join-Path $Dir "extrablockerd-windows-$arch.exe")) -or (Test-Path (Join-Path $Dir 'extrablockerd.exe'))
    return ($c -and $d)
}

# Through irm | iex there is no script folder, so the programs come from the release.
$url = $env:EXTRABLOCKER_URL
if (-not $url -and -not (Test-Programs $From)) { $url = $ReleaseUrl }
if ($url) {
    $url = $url.TrimEnd('/')
    $work = Join-Path $env:TEMP ('extrablocker-' + [guid]::NewGuid())
    New-Item -ItemType Directory -Path $work | Out-Null
    Write-Host (Say 'fetchFrom' $url)
    $list = Join-Path $work 'SHA256SUMS'
    Invoke-WebRequest -Uri "$url/SHA256SUMS" -OutFile $list -UseBasicParsing
    $hash = $null
    $name = $null
    foreach ($line in Get-Content $list) {
        if ($line -cmatch "^([0-9a-f]{64})  \*?(ExtraBlocker-[0-9][0-9A-Za-z.+_-]*-windows-$arch\.zip)$") {
            $hash = $Matches[1]
            $name = $Matches[2]
            break
        }
    }
    if (-not $name) { throw (Say 'noPackageWin' $url) }
    Write-Host (Say 'fetching' $name)
    $zip = Join-Path $work $name
    Invoke-WebRequest -Uri "$url/$name" -OutFile $zip -UseBasicParsing
    if ((Get-FileHash -Path $zip -Algorithm SHA256).Hash.ToLower() -ne $hash) {
        throw (Say 'badSum' $name)
    }
    Write-Host (Say 'sumOK' $name)
    Expand-Archive -Path $zip -DestinationPath $work
    $From = Join-Path $work ($name -replace '\.zip$', '')
}
if (-not $From) { $From = (Get-Location).Path }

$cli = Join-Path $From "extrablocker-windows-$arch.exe"
if (-not (Test-Path $cli)) { $cli = Join-Path $From 'extrablocker.exe' }
$daemon = Join-Path $From "extrablockerd-windows-$arch.exe"
if (-not (Test-Path $daemon)) { $daemon = Join-Path $From 'extrablockerd.exe' }
if (-not (Test-Path $cli) -or -not (Test-Path $daemon)) { throw (Say 'notFoundWin' $From) }

# Both programs must be listed and match. A download without SHA256SUMS is refused.
$sums = Join-Path $From 'SHA256SUMS'
if (Test-Path $sums) {
    $want = @((Split-Path $cli -Leaf), (Split-Path $daemon -Leaf))
    $checked = 0
    foreach ($line in Get-Content $sums) {
        $parts = $line -split '\s+', 2
        if ($parts.Count -ne 2) { continue }
        $file = $parts[1].TrimStart('*')
        if ($want -contains $file) {
            $actual = (Get-FileHash -Path (Join-Path $From $file) -Algorithm SHA256).Hash.ToLower()
            if ($actual -ne $parts[0].ToLower()) { throw (Say 'wrongSum' $file) }
            $checked++
        }
    }
    if ($checked -ne 2) { throw (Say 'sumsLack' ($want -join ', ')) }
    Write-Host (Say 'sumsOK')
} elseif ($url) {
    throw (Say 'noSumsFile' $url)
} else {
    Write-Host (Say 'unchecked' $From)
}

$arguments = @('install', '--from', "`"$From`"", '--lang', $Lang)
if ($Plan) { $arguments += '--plan' }
$principal = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    & $cli @arguments
} else {
    Write-Host (Say 'needAdminWin')
    Start-Process -FilePath $cli -ArgumentList $arguments -Verb RunAs -Wait
}
