#!/bin/sh
# Extra Blocker: install on macOS or Linux.
#
#   curl -fsSL https://raw.githubusercontent.com/3h4/extrablocker/main/install.sh | sh
#                                      fetches the latest version from GitHub
#   ... | sh -s -- --lang de           the same, speaking German (the website adds
#                                      the language of its page)
#   sh install.sh                      the programs beside the script (such as dist/),
#                                      otherwise the latest version from GitHub
#   sh install.sh --from FOLDER        the programs in FOLDER
#   EXTRABLOCKER_URL=https://... sh install.sh
#                                      fetches from another address with SHA256SUMS
#                                      and the packages
#
# From the internet it fetches SHA256SUMS first and then the package for the
# computer, which must match it. On macOS that is the installer package, which runs
# with installer. If the account is not an administrator, the script asks for an
# administrator's name and password, and macOS runs installer with them. On Linux
# the archive is unpacked and the programs in it are installed as from a folder.
#
# Programs in a folder are checked against SHA256SUMS and installed with
# "extrablocker install" as an administrator. It shows what will happen and asks
# before anything changes. Other flags are passed on.
#
#   --plan        shows what would happen and changes nothing
#   --yes         asks nothing
#   --no-santa    does not install Santa
#   --lang CODE   the language to speak: en zh hi es fr ar bn pt ru ur id de ja tr sv.
#                 Without it EXTRABLOCKER_LANG, then the computer's language, then
#                 English. It is passed on to "extrablocker install".
#
# The texts are in this file, since nothing else of Extra Blocker is on the computer
# yet when it runs, English first and the other 14 languages after it.
set -eu

script_url=https://raw.githubusercontent.com/3h4/extrablocker/main/install.sh
release_url=https://github.com/3h4/extrablocker/releases/latest/download

# The language: --lang, EXTRABLOCKER_LANG, the computer's, English.
lang=""
lang_given=no
prev=""
for a in "$@"; do
    case "$prev" in --lang) lang=$a; lang_given=yes ;; esac
    case "$a" in --lang=*) lang=${a#--lang=}; lang_given=yes ;; esac
    prev=$a
done
if [ -z "$lang" ]; then lang=${EXTRABLOCKER_LANG:-}; fi
if [ -z "$lang" ] && [ "$(uname -s)" = Darwin ]; then
    lang=$(defaults read -g AppleLanguages 2>/dev/null | sed -n '2s/[[:space:]",]//gp' || true)
fi
if [ -z "$lang" ]; then lang=${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}; fi
lang=$(printf '%s' "$lang" | sed 's/[-_.@].*//' | tr '[:upper:]' '[:lower:]')
case "$lang" in
    en | zh | hi | es | fr | ar | bn | pt | ru | ur | id | de | ja | tr | sv) ;;
    *) lang=en ;;
esac

# The texts, one function per language. %s is filled in.
texts_en() { # English
    m_cpu='Unknown processor: %s'
    m_os='This script is for macOS and Linux. On Windows, use install.ps1'
    m_fromNeeds='--from needs a folder'
    m_langNeeds='--lang needs a language, such as --lang de'
    m_yesno='[y/N]'
    m_yes='y yes'
    m_adminName='Name of an administrator: '
    m_noAccount='There is no account called %s.'
    m_notAdmin='%s is not an administrator on this computer.'
    m_password='Password for %s: '
    m_loginFailed='Could not sign in as %s. Wrong password?'
    m_fetchFrom='Fetching Extra Blocker from %s'
    m_noSums='Could not fetch SHA256SUMS from %s'
    m_noPackage='SHA256SUMS at %s has no package for %s'
    m_macTitle='Extra Blocker %s for macOS'
    m_macPrograms='The programs extrablocker and extrablockerd go in /usr/local/bin, and the app in Applications.'
    m_macService='The service becomes the computer'\''s DNS, but only after it has answered a health check. The old DNS settings are saved first.'
    m_macSanta='Santa from North Pole Security is installed if the computer has macOS 14 or later and does not already have the same or a newer Santa. Santa keeps the apps in your lists from starting. Leave it out with --no-santa.'
    m_macNoSanta='Santa is not installed.'
    m_macProfile='A profile that turns off secure DNS in the browsers opens for your approval.'
    m_recovery='If something goes wrong, this command gives the DNS back at once:'
    m_askInstall='Install Extra Blocker %s?'
    m_cancelled='Cancelled, nothing was changed.'
    m_needAdmin='Your account is not an administrator, so the name and password of an administrator are needed.'
    m_fetching='Fetching %s'
    m_badSum='%s does not match SHA256SUMS, stopping.'
    m_planOK='The package matches. Without --plan it is installed as an administrator with'
    m_planNoSanta='and without Santa.'
    m_failed='The installation failed. The log is in /var/log/install.log.'
    m_done='Extra Blocker is installed and the service is running.'
    m_approveIntro='Two things need your approval in System Settings, since macOS does not let an installer do them:'
    m_approveProfile='The profile that turns off secure DNS in the browsers. It is under Privacy and Security, Profiles, or in newer macOS under General, Device Management.'
    m_approveSanta='Santa, if it was installed. Allow the system extension from Santa under Privacy and Security in macOS 14, or under General, Login Items and Extensions in newer macOS. Then turn on com.northpolesec.santa.daemon under Privacy and Security, Full Disk Access. Until then the apps are only closed once a minute and can be started again in between.'
    m_appInApps='The Extra Blocker app is in Applications. Under Apps it shows whether Santa is still waiting.'
    m_notFound='Cannot find extrablocker and extrablockerd in %s'
    m_sumsLack='SHA256SUMS lacks %s'
    m_noSumsFile='The package from %s has no SHA256SUMS, stopping.'
    m_unchecked='Note: no SHA256SUMS in %s, the programs are not checked.'
    m_sudo='The installation needs an administrator. sudo asks for the password.'
    m_notAdminHint='If your account is not an administrator: %s'
}
texts_zh() { # Chinese
    m_cpu='未知处理器：%s'
    m_os='这个脚本适用于 macOS 和 Linux。在 Windows 上请用 install.ps1'
    m_fromNeeds='--from 需要一个文件夹'
    m_langNeeds='--lang 需要一种语言，例如 --lang de'
    m_yesno='[y/N]'
    m_yes='y 是'
    m_adminName='管理员的名称：'
    m_noAccount='没有名为 %s 的账户。'
    m_notAdmin='%s 不是这台电脑的管理员。'
    m_password='%s 的密码：'
    m_loginFailed='无法以 %s 身份登录。密码错误？'
    m_fetchFrom='正在从 %s 下载 Extra Blocker'
    m_noSums='无法从 %s 下载 SHA256SUMS'
    m_noPackage='%s 上的 SHA256SUMS 中没有适用于 %s 的软件包'
    m_macTitle='适用于 macOS 的 Extra Blocker %s'
    m_macPrograms='程序 extrablocker 和 extrablockerd 放在 /usr/local/bin，App 放在“应用程序”中。'
    m_macService='服务会成为电脑的 DNS，但只在回答了健康检查之后。旧的 DNS 设置会先保存起来。'
    m_macSanta='如果电脑是 macOS 14 或更高版本，且还没有相同或更新的 Santa，会安装 North Pole Security 的 Santa。Santa 阻止你列表中的 App 启动。用 --no-santa 可以不装。'
    m_macNoSanta='不安装 Santa。'
    m_macProfile='会打开一个关闭浏览器安全 DNS 的描述文件，等你批准。'
    m_recovery='如果出了问题，这个命令会立即交还 DNS：'
    m_askInstall='安装 Extra Blocker %s？'
    m_cancelled='已取消，没有任何改动。'
    m_needAdmin='你的账户不是管理员，所以需要一位管理员的名称和密码。'
    m_fetching='正在下载 %s'
    m_badSum='%s 与 SHA256SUMS 不符，已停止。'
    m_planOK='软件包相符。不加 --plan 时会以管理员身份这样安装'
    m_planNoSanta='并且不装 Santa。'
    m_failed='安装失败。日志在 /var/log/install.log。'
    m_done='Extra Blocker 已安装，服务正在运行。'
    m_approveIntro='有两件事需要你在系统设置中批准，因为 macOS 不允许安装程序代劳：'
    m_approveProfile='关闭浏览器安全 DNS 的描述文件。它在“隐私与安全性，描述文件”中，较新的 macOS 在“通用，设备管理”中。'
    m_approveSanta='Santa，如果安装了的话。在 macOS 14 的“隐私与安全性”中，或在较新 macOS 的“通用，登录项与扩展”中允许 Santa 的系统扩展。然后在“隐私与安全性，完全磁盘访问权限”中打开 com.northpolesec.santa.daemon。在此之前 App 每分钟只关闭一次，期间可以再次打开。'
    m_appInApps='Extra Blocker App 在“应用程序”中。它会在 App 页面显示 Santa 是否仍在等待。'
    m_notFound='在 %s 中找不到 extrablocker 和 extrablockerd'
    m_sumsLack='SHA256SUMS 中缺少 %s'
    m_noSumsFile='来自 %s 的软件包没有 SHA256SUMS，已停止。'
    m_unchecked='注意：%s 中没有 SHA256SUMS，不会检查这些程序。'
    m_sudo='安装需要管理员。sudo 会询问密码。'
    m_notAdminHint='如果你的账户不是管理员：%s'
}
texts_hi() { # Hindi
    m_cpu='अज्ञात प्रोसेसर: %s'
    m_os='यह स्क्रिप्ट macOS और Linux के लिए है। Windows पर install.ps1 इस्तेमाल करें'
    m_fromNeeds='--from को एक फ़ोल्डर चाहिए'
    m_langNeeds='--lang को एक भाषा चाहिए, जैसे --lang de'
    m_yesno='[y/N]'
    m_yes='y हाँ haan'
    m_adminName='किसी एडमिनिस्ट्रेटर का नाम: '
    m_noAccount='%s नाम का कोई खाता नहीं है।'
    m_notAdmin='%s इस कंप्यूटर पर एडमिनिस्ट्रेटर नहीं है।'
    m_password='%s का पासवर्ड: '
    m_loginFailed='%s के रूप में साइन इन नहीं हो सका। पासवर्ड ग़लत है?'
    m_fetchFrom='%s से Extra Blocker डाउनलोड हो रहा है'
    m_noSums='%s से SHA256SUMS डाउनलोड नहीं हो सका'
    m_noPackage='%s पर SHA256SUMS में %s के लिए कोई पैकेज नहीं है'
    m_macTitle='macOS के लिए Extra Blocker %s'
    m_macPrograms='प्रोग्राम extrablocker और extrablockerd /usr/local/bin में जाते हैं, और ऐप ऐप्लिकेशन में।'
    m_macService='सेवा कंप्यूटर का DNS बनती है, पर सिर्फ़ हेल्थ चेक का जवाब देने के बाद। पुरानी DNS सेटिंग्ज़ पहले सहेजी जाती हैं।'
    m_macSanta='अगर कंप्यूटर पर macOS 14 या नया है और पहले से वही या नया Santa नहीं है, तो North Pole Security का Santa इंस्टॉल होता है। Santa आपकी सूचियों के ऐप को शुरू होने से रोकता है। --no-santa से इसे छोड़ें।'
    m_macNoSanta='Santa इंस्टॉल नहीं होता।'
    m_macProfile='ब्राउज़र में सुरक्षित DNS बंद करने वाली एक प्रोफ़ाइल आपकी मंज़ूरी के लिए खुलती है।'
    m_recovery='अगर कुछ गड़बड़ हो, तो यह कमांड DNS तुरंत वापस देता है:'
    m_askInstall='Extra Blocker %s इंस्टॉल करें?'
    m_cancelled='रद्द किया, कुछ नहीं बदला।'
    m_needAdmin='आपका खाता एडमिनिस्ट्रेटर नहीं है, इसलिए किसी एडमिनिस्ट्रेटर का नाम और पासवर्ड चाहिए।'
    m_fetching='%s डाउनलोड हो रहा है'
    m_badSum='%s SHA256SUMS से मेल नहीं खाता, रोका जा रहा है।'
    m_planOK='पैकेज मेल खाता है। --plan के बिना यह एडमिनिस्ट्रेटर के रूप में इससे इंस्टॉल होता है'
    m_planNoSanta='और Santa के बिना।'
    m_failed='इंस्टॉलेशन विफल रहा। लॉग /var/log/install.log में है।'
    m_done='Extra Blocker इंस्टॉल हो गया है और सेवा चल रही है।'
    m_approveIntro='दो चीज़ों के लिए सिस्टम सेटिंग्ज़ में आपकी मंज़ूरी चाहिए, क्योंकि macOS किसी इंस्टॉलर को ये करने नहीं देता:'
    m_approveProfile='ब्राउज़र में सुरक्षित DNS बंद करने वाली प्रोफ़ाइल। यह गोपनीयता और सुरक्षा, प्रोफ़ाइल में है, या नए macOS में सामान्य, डिवाइस प्रबंधन में।'
    m_approveSanta='Santa, अगर इंस्टॉल हुआ है। macOS 14 में गोपनीयता और सुरक्षा में, या नए macOS में सामान्य, लॉगिन आइटम और एक्सटेंशन में Santa के सिस्टम एक्सटेंशन को अनुमति दें। फिर गोपनीयता और सुरक्षा, पूर्ण डिस्क एक्सेस में com.northpolesec.santa.daemon चालू करें। तब तक ऐप सिर्फ़ हर मिनट एक बार बंद होते हैं और बीच में फिर खोले जा सकते हैं।'
    m_appInApps='Extra Blocker ऐप ऐप्लिकेशन में है। ऐप वाले हिस्से में यह दिखाता है कि Santa अब भी इंतज़ार कर रहा है या नहीं।'
    m_notFound='%s में extrablocker और extrablockerd नहीं मिले'
    m_sumsLack='SHA256SUMS में %s नहीं है'
    m_noSumsFile='%s से आए पैकेज में SHA256SUMS नहीं है, रोका जा रहा है।'
    m_unchecked='ध्यान दें: %s में SHA256SUMS नहीं है, प्रोग्राम जाँचे नहीं जाते।'
    m_sudo='इंस्टॉलेशन के लिए एडमिनिस्ट्रेटर चाहिए। sudo पासवर्ड पूछेगा।'
    m_notAdminHint='अगर आपका खाता एडमिनिस्ट्रेटर नहीं है: %s'
}
texts_es() { # Spanish
    m_cpu='Procesador desconocido: %s'
    m_os='Este script es para macOS y Linux. En Windows, usa install.ps1'
    m_fromNeeds='--from necesita una carpeta'
    m_langNeeds='--lang necesita un idioma, por ejemplo --lang de'
    m_yesno='[s/N]'
    m_yes='s sí si'
    m_adminName='Nombre de un administrador: '
    m_noAccount='No hay ninguna cuenta llamada %s.'
    m_notAdmin='%s no es administrador en este ordenador.'
    m_password='Contraseña de %s: '
    m_loginFailed='No se pudo iniciar sesión como %s. ¿Contraseña incorrecta?'
    m_fetchFrom='Descargando Extra Blocker de %s'
    m_noSums='No se pudo descargar SHA256SUMS de %s'
    m_noPackage='SHA256SUMS en %s no tiene paquete para %s'
    m_macTitle='Extra Blocker %s para macOS'
    m_macPrograms='Los programas extrablocker y extrablockerd van a /usr/local/bin, y la app a Aplicaciones.'
    m_macService='El servicio pasa a ser el DNS del ordenador, pero solo después de responder a una comprobación de salud. Los ajustes de DNS anteriores se guardan antes.'
    m_macSanta='Santa de North Pole Security se instala si el ordenador tiene macOS 14 o posterior y no tiene ya el mismo Santa o uno más nuevo. Santa impide que las apps de tus listas se abran. Déjalo fuera con --no-santa.'
    m_macNoSanta='Santa no se instala.'
    m_macProfile='Se abre para tu aprobación un perfil que desactiva el DNS seguro en los navegadores.'
    m_recovery='Si algo sale mal, este comando devuelve el DNS enseguida:'
    m_askInstall='¿Instalar Extra Blocker %s?'
    m_cancelled='Cancelado, no se cambió nada.'
    m_needAdmin='Tu cuenta no es de administrador, así que hacen falta el nombre y la contraseña de un administrador.'
    m_fetching='Descargando %s'
    m_badSum='%s no coincide con SHA256SUMS, se detiene.'
    m_planOK='El paquete coincide. Sin --plan se instala como administrador con'
    m_planNoSanta='y sin Santa.'
    m_failed='La instalación falló. El registro está en /var/log/install.log.'
    m_done='Extra Blocker está instalado y el servicio funciona.'
    m_approveIntro='Dos cosas necesitan tu aprobación en Ajustes del Sistema, porque macOS no deja que un instalador las haga:'
    m_approveProfile='El perfil que desactiva el DNS seguro en los navegadores. Está en Privacidad y seguridad, Perfiles, o en macOS más reciente en General, Gestión de dispositivos.'
    m_approveSanta='Santa, si se instaló. Permite la extensión del sistema de Santa en Privacidad y seguridad en macOS 14, o en General, Ítems de inicio y extensiones en macOS más reciente. Luego activa com.northpolesec.santa.daemon en Privacidad y seguridad, Acceso total al disco. Hasta entonces las apps solo se cierran una vez por minuto y se pueden volver a abrir entre medias.'
    m_appInApps='La app Extra Blocker está en Aplicaciones. En Apps muestra si Santa sigue esperando.'
    m_notFound='No se encuentran extrablocker y extrablockerd en %s'
    m_sumsLack='A SHA256SUMS le falta %s'
    m_noSumsFile='El paquete de %s no tiene SHA256SUMS, se detiene.'
    m_unchecked='Nota: no hay SHA256SUMS en %s, los programas no se comprueban.'
    m_sudo='La instalación necesita un administrador. sudo pide la contraseña.'
    m_notAdminHint='Si tu cuenta no es de administrador: %s'
}
texts_fr() { # French
    m_cpu='Processeur inconnu : %s'
    m_os='Ce script est pour macOS et Linux. Sous Windows, utilisez install.ps1'
    m_fromNeeds='--from demande un dossier'
    m_langNeeds='--lang demande une langue, par exemple --lang de'
    m_yesno='[o/N]'
    m_yes='o oui'
    m_adminName='Nom d’un administrateur : '
    m_noAccount='Aucun compte ne s’appelle %s.'
    m_notAdmin='%s n’est pas administrateur sur cet ordinateur.'
    m_password='Mot de passe de %s : '
    m_loginFailed='Impossible de se connecter en tant que %s. Mauvais mot de passe ?'
    m_fetchFrom='Téléchargement d’Extra Blocker depuis %s'
    m_noSums='Impossible de télécharger SHA256SUMS depuis %s'
    m_noPackage='SHA256SUMS sur %s n’a pas de paquet pour %s'
    m_macTitle='Extra Blocker %s pour macOS'
    m_macPrograms='Les programmes extrablocker et extrablockerd vont dans /usr/local/bin, et l’app dans Applications.'
    m_macService='Le service devient le DNS de l’ordinateur, mais seulement après avoir répondu à un contrôle de santé. Les anciens réglages DNS sont sauvegardés avant.'
    m_macSanta='Santa de North Pole Security est installé si l’ordinateur a macOS 14 ou plus récent et n’a pas déjà le même Santa ou un plus récent. Santa empêche les apps de vos listes de démarrer. Laissez-le de côté avec --no-santa.'
    m_macNoSanta='Santa n’est pas installé.'
    m_macProfile='Un profil qui désactive le DNS sécurisé dans les navigateurs s’ouvre pour votre accord.'
    m_recovery='Si quelque chose tourne mal, cette commande rend le DNS tout de suite :'
    m_askInstall='Installer Extra Blocker %s ?'
    m_cancelled='Annulé, rien n’a changé.'
    m_needAdmin='Votre compte n’est pas administrateur, il faut donc le nom et le mot de passe d’un administrateur.'
    m_fetching='Téléchargement de %s'
    m_badSum='%s ne correspond pas à SHA256SUMS, arrêt.'
    m_planOK='Le paquet correspond. Sans --plan il est installé en administrateur avec'
    m_planNoSanta='et sans Santa.'
    m_failed='L’installation a échoué. Le journal est dans /var/log/install.log.'
    m_done='Extra Blocker est installé et le service tourne.'
    m_approveIntro='Deux choses demandent votre accord dans Réglages Système, car macOS ne laisse aucun installateur les faire :'
    m_approveProfile='Le profil qui désactive le DNS sécurisé dans les navigateurs. Il est sous Confidentialité et sécurité, Profils, ou dans un macOS plus récent sous Général, Gestion des appareils.'
    m_approveSanta='Santa, s’il a été installé. Autorisez l’extension système de Santa sous Confidentialité et sécurité dans macOS 14, ou sous Général, Ouverture et extensions dans un macOS plus récent. Activez ensuite com.northpolesec.santa.daemon sous Confidentialité et sécurité, Accès complet au disque. D’ici là, les apps ne sont fermées qu’une fois par minute et peuvent être relancées entre-temps.'
    m_appInApps='L’app Extra Blocker est dans Applications. Sous Apps, elle montre si Santa attend encore.'
    m_notFound='extrablocker et extrablockerd sont introuvables dans %s'
    m_sumsLack='Il manque %s dans SHA256SUMS'
    m_noSumsFile='Le paquet de %s n’a pas de SHA256SUMS, arrêt.'
    m_unchecked='Remarque : pas de SHA256SUMS dans %s, les programmes ne sont pas vérifiés.'
    m_sudo='L’installation demande un administrateur. sudo demande le mot de passe.'
    m_notAdminHint='Si votre compte n’est pas administrateur : %s'
}
texts_ar() { # Arabic
    m_cpu='معالج غير معروف: %s'
    m_os='هذا النص البرمجي لـ macOS وLinux. على Windows استخدم install.ps1'
    m_fromNeeds='يحتاج --from إلى مجلد'
    m_langNeeds='يحتاج --lang إلى لغة، مثل --lang de'
    m_yesno='[y/N]'
    m_yes='y نعم'
    m_adminName='اسم مسؤول: '
    m_noAccount='لا يوجد حساب باسم %s.'
    m_notAdmin='%s ليس مسؤولًا على هذا الحاسوب.'
    m_password='كلمة مرور %s: '
    m_loginFailed='تعذّر تسجيل الدخول باسم %s. هل كلمة المرور خاطئة؟'
    m_fetchFrom='يجري تنزيل Extra Blocker من %s'
    m_noSums='تعذّر تنزيل SHA256SUMS من %s'
    m_noPackage='لا يحتوي SHA256SUMS في %s على حزمة لـ %s'
    m_macTitle='Extra Blocker %s لنظام macOS'
    m_macPrograms='يوضع البرنامجان extrablocker وextrablockerd في /usr/local/bin، والتطبيق في التطبيقات.'
    m_macService='تصبح الخدمة DNS الحاسوب، لكن فقط بعد أن تجيب على فحص سلامة. وتُحفظ إعدادات DNS القديمة أولًا.'
    m_macSanta='يُثبّت Santa من North Pole Security إن كان في الحاسوب macOS 14 أو أحدث ولم يكن فيه Santa نفسه أو أحدث. يمنع Santa تطبيقات قوائمك من البدء. استبعده بـ --no-santa.'
    m_macNoSanta='لن يُثبّت Santa.'
    m_macProfile='يُفتح ملف تعريف يوقف DNS الآمن في المتصفحات لتوافق عليه.'
    m_recovery='إذا حدث خطأ، يعيد هذا الأمر الـ DNS فورًا:'
    m_askInstall='تثبيت Extra Blocker %s؟'
    m_cancelled='أُلغي، ولم يتغير شيء.'
    m_needAdmin='حسابك ليس مسؤولًا، لذا يلزم اسم مسؤول وكلمة مروره.'
    m_fetching='يجري تنزيل %s'
    m_badSum='%s لا يطابق SHA256SUMS، يجري الإيقاف.'
    m_planOK='الحزمة مطابقة. من دون --plan تُثبّت بصفة مسؤول بالأمر'
    m_planNoSanta='ومن دون Santa.'
    m_failed='فشل التثبيت. السجل في /var/log/install.log.'
    m_done='ثُبّت Extra Blocker والخدمة تعمل.'
    m_approveIntro='أمران يحتاجان إلى موافقتك في إعدادات النظام، لأن macOS لا يسمح لأي مثبّت بفعلهما:'
    m_approveProfile='ملف التعريف الذي يوقف DNS الآمن في المتصفحات. تجده ضمن الخصوصية والأمن، ملفات التعريف، أو في macOS الأحدث ضمن عام، إدارة الجهاز.'
    m_approveSanta='Santa، إن ثُبّت. اسمح بامتداد النظام من Santa ضمن الخصوصية والأمن في macOS 14، أو ضمن عام، عناصر تسجيل الدخول والإضافات في macOS الأحدث. ثم شغّل com.northpolesec.santa.daemon ضمن الخصوصية والأمن، الوصول الكامل إلى القرص. حتى ذلك الحين تُغلق التطبيقات مرة كل دقيقة فقط ويمكن فتحها مجددًا في الأثناء.'
    m_appInApps='تطبيق Extra Blocker موجود في التطبيقات. ويعرض في قسم التطبيقات إن كان Santa لا يزال ينتظر.'
    m_notFound='تعذّر العثور على extrablocker وextrablockerd في %s'
    m_sumsLack='ينقص SHA256SUMS ما يلي: %s'
    m_noSumsFile='الحزمة القادمة من %s بلا SHA256SUMS، يجري الإيقاف.'
    m_unchecked='ملاحظة: لا يوجد SHA256SUMS في %s، فلن تُفحص البرامج.'
    m_sudo='يحتاج التثبيت إلى مسؤول. سيطلب sudo كلمة المرور.'
    m_notAdminHint='إن لم يكن حسابك مسؤولًا: %s'
}
texts_bn() { # Bengali
    m_cpu='অজানা প্রসেসর: %s'
    m_os='এই স্ক্রিপ্ট macOS আর Linux এর জন্য। Windows এ install.ps1 ব্যবহার করুন'
    m_fromNeeds='--from এর একটি ফোল্ডার দরকার'
    m_langNeeds='--lang এর একটি ভাষা দরকার, যেমন --lang de'
    m_yesno='[y/N]'
    m_yes='y হ্যাঁ'
    m_adminName='একজন অ্যাডমিনিস্ট্রেটরের নাম: '
    m_noAccount='%s নামে কোনো অ্যাকাউন্ট নেই।'
    m_notAdmin='%s এই কম্পিউটারে অ্যাডমিনিস্ট্রেটর নয়।'
    m_password='%s এর পাসওয়ার্ড: '
    m_loginFailed='%s হিসেবে সাইন ইন করা গেল না। ভুল পাসওয়ার্ড?'
    m_fetchFrom='%s থেকে Extra Blocker ডাউনলোড হচ্ছে'
    m_noSums='%s থেকে SHA256SUMS ডাউনলোড করা গেল না'
    m_noPackage='%s এর SHA256SUMS এ %s এর জন্য কোনো প্যাকেজ নেই'
    m_macTitle='macOS এর জন্য Extra Blocker %s'
    m_macPrograms='extrablocker আর extrablockerd প্রোগ্রাম /usr/local/bin এ যায়, আর অ্যাপটি অ্যাপ্লিকেশনে।'
    m_macService='পরিষেবাটি কম্পিউটারের DNS হয়, কিন্তু শুধু একটি হেলথ চেকের উত্তর দেওয়ার পরে। পুরনো DNS সেটিংস আগে সংরক্ষণ করা হয়।'
    m_macSanta='কম্পিউটারে macOS 14 বা নতুন থাকলে এবং আগে থেকে একই বা নতুন Santa না থাকলে North Pole Security এর Santa ইনস্টল হয়। Santa আপনার তালিকার অ্যাপগুলোকে চালু হতে দেয় না। --no-santa দিয়ে বাদ দিন।'
    m_macNoSanta='Santa ইনস্টল হয় না।'
    m_macProfile='ব্রাউজারে সুরক্ষিত DNS বন্ধ করার একটি প্রোফাইল আপনার অনুমোদনের জন্য খোলে।'
    m_recovery='কিছু ভুল হলে এই কমান্ড সঙ্গে সঙ্গে DNS ফিরিয়ে দেয়:'
    m_askInstall='Extra Blocker %s ইনস্টল করবেন?'
    m_cancelled='বাতিল হলো, কিছুই বদলায়নি।'
    m_needAdmin='আপনার অ্যাকাউন্ট অ্যাডমিনিস্ট্রেটর নয়, তাই একজন অ্যাডমিনিস্ট্রেটরের নাম আর পাসওয়ার্ড দরকার।'
    m_fetching='%s ডাউনলোড হচ্ছে'
    m_badSum='%s SHA256SUMS এর সঙ্গে মেলে না, থামানো হচ্ছে।'
    m_planOK='প্যাকেজ মেলে। --plan ছাড়া এটি অ্যাডমিনিস্ট্রেটর হিসেবে এভাবে ইনস্টল হয়'
    m_planNoSanta='এবং Santa ছাড়া।'
    m_failed='ইনস্টলেশন ব্যর্থ হয়েছে। লগ /var/log/install.log এ আছে।'
    m_done='Extra Blocker ইনস্টল হয়েছে এবং পরিষেবা চলছে।'
    m_approveIntro='দুটি জিনিসে সিস্টেম সেটিংসে আপনার অনুমোদন লাগে, কারণ macOS কোনো ইনস্টলারকে এগুলো করতে দেয় না:'
    m_approveProfile='ব্রাউজারে সুরক্ষিত DNS বন্ধ করার প্রোফাইল। এটি গোপনীয়তা ও নিরাপত্তা, প্রোফাইলে আছে, বা নতুন macOS এ সাধারণ, ডিভাইস ব্যবস্থাপনায়।'
    m_approveSanta='Santa, যদি ইনস্টল হয়ে থাকে। macOS 14 এ গোপনীয়তা ও নিরাপত্তায়, বা নতুন macOS এ সাধারণ, লগইন আইটেম ও এক্সটেনশনে Santa এর সিস্টেম এক্সটেনশন অনুমোদন করুন। তারপর গোপনীয়তা ও নিরাপত্তা, সম্পূর্ণ ডিস্ক অ্যাক্সেসে com.northpolesec.santa.daemon চালু করুন। ততক্ষণ অ্যাপগুলো শুধু প্রতি মিনিটে একবার বন্ধ হয় এবং মাঝে আবার খোলা যায়।'
    m_appInApps='Extra Blocker অ্যাপটি অ্যাপ্লিকেশনে আছে। অ্যাপ অংশে এটি দেখায় Santa এখনো অপেক্ষা করছে কি না।'
    m_notFound='%s এ extrablocker আর extrablockerd পাওয়া যাচ্ছে না'
    m_sumsLack='SHA256SUMS এ %s নেই'
    m_noSumsFile='%s থেকে আসা প্যাকেজে SHA256SUMS নেই, থামানো হচ্ছে।'
    m_unchecked='লক্ষ্য করুন: %s এ SHA256SUMS নেই, প্রোগ্রামগুলো যাচাই হয় না।'
    m_sudo='ইনস্টলেশনে অ্যাডমিনিস্ট্রেটর লাগে। sudo পাসওয়ার্ড চাইবে।'
    m_notAdminHint='আপনার অ্যাকাউন্ট অ্যাডমিনিস্ট্রেটর না হলে: %s'
}
texts_pt() { # Portuguese
    m_cpu='Processador desconhecido: %s'
    m_os='Este script é para macOS e Linux. No Windows, use install.ps1'
    m_fromNeeds='--from precisa de uma pasta'
    m_langNeeds='--lang precisa de um idioma, por exemplo --lang de'
    m_yesno='[s/N]'
    m_yes='s sim'
    m_adminName='Nome de um administrador: '
    m_noAccount='Não existe nenhuma conta chamada %s.'
    m_notAdmin='%s não é administrador neste computador.'
    m_password='Senha de %s: '
    m_loginFailed='Não foi possível entrar como %s. Senha errada?'
    m_fetchFrom='Baixando o Extra Blocker de %s'
    m_noSums='Não foi possível baixar SHA256SUMS de %s'
    m_noPackage='SHA256SUMS em %s não tem pacote para %s'
    m_macTitle='Extra Blocker %s para macOS'
    m_macPrograms='Os programas extrablocker e extrablockerd vão para /usr/local/bin, e o app para Aplicativos.'
    m_macService='O serviço vira o DNS do computador, mas só depois de responder a uma verificação de saúde. Os ajustes de DNS antigos são salvos antes.'
    m_macSanta='O Santa da North Pole Security é instalado se o computador tiver o macOS 14 ou posterior e ainda não tiver o mesmo Santa ou um mais novo. O Santa impede que os apps das suas listas abram. Deixe de fora com --no-santa.'
    m_macNoSanta='O Santa não é instalado.'
    m_macProfile='Um perfil que desliga o DNS seguro nos navegadores abre para a sua aprovação.'
    m_recovery='Se algo der errado, este comando devolve o DNS na hora:'
    m_askInstall='Instalar o Extra Blocker %s?'
    m_cancelled='Cancelado, nada mudou.'
    m_needAdmin='Sua conta não é de administrador, então são necessários o nome e a senha de um administrador.'
    m_fetching='Baixando %s'
    m_badSum='%s não confere com SHA256SUMS, parando.'
    m_planOK='O pacote confere. Sem --plan ele é instalado como administrador com'
    m_planNoSanta='e sem o Santa.'
    m_failed='A instalação falhou. O registro está em /var/log/install.log.'
    m_done='O Extra Blocker está instalado e o serviço está rodando.'
    m_approveIntro='Duas coisas precisam da sua aprovação nos Ajustes do Sistema, porque o macOS não deixa um instalador fazê-las:'
    m_approveProfile='O perfil que desliga o DNS seguro nos navegadores. Ele fica em Privacidade e Segurança, Perfis, ou no macOS mais novo em Geral, Gerenciamento de Dispositivos.'
    m_approveSanta='O Santa, se foi instalado. Permita a extensão de sistema do Santa em Privacidade e Segurança no macOS 14, ou em Geral, Itens de Início e Extensões no macOS mais novo. Depois ative com.northpolesec.santa.daemon em Privacidade e Segurança, Acesso Total ao Disco. Até lá, os apps só são fechados uma vez por minuto e podem ser abertos de novo nesse meio tempo.'
    m_appInApps='O app Extra Blocker fica em Aplicativos. Em Apps ele mostra se o Santa ainda está esperando.'
    m_notFound='Não foi possível encontrar extrablocker e extrablockerd em %s'
    m_sumsLack='Falta %s no SHA256SUMS'
    m_noSumsFile='O pacote de %s não tem SHA256SUMS, parando.'
    m_unchecked='Observação: não há SHA256SUMS em %s, os programas não são verificados.'
    m_sudo='A instalação precisa de um administrador. O sudo pede a senha.'
    m_notAdminHint='Se a sua conta não for de administrador: %s'
}
texts_ru() { # Russian
    m_cpu='Неизвестный процессор: %s'
    m_os='Этот скрипт для macOS и Linux. В Windows используйте install.ps1'
    m_fromNeeds='--from нужна папка'
    m_langNeeds='--lang нужен язык, например --lang de'
    m_yesno='[д/N]'
    m_yes='д да'
    m_adminName='Имя администратора: '
    m_noAccount='Учётной записи %s нет.'
    m_notAdmin='%s не администратор на этом компьютере.'
    m_password='Пароль для %s: '
    m_loginFailed='Не удалось войти как %s. Неверный пароль?'
    m_fetchFrom='Загрузка Extra Blocker с %s'
    m_noSums='Не удалось загрузить SHA256SUMS с %s'
    m_noPackage='В SHA256SUMS на %s нет пакета для %s'
    m_macTitle='Extra Blocker %s для macOS'
    m_macPrograms='Программы extrablocker и extrablockerd ставятся в /usr/local/bin, а приложение в Программы.'
    m_macService='Служба становится DNS компьютера, но только после ответа на проверочный запрос. Старые настройки DNS сначала сохраняются.'
    m_macSanta='Santa от North Pole Security устанавливается, если на компьютере macOS 14 или новее и ещё нет такого же или более нового Santa. Santa не даёт запускаться приложениям из ваших списков. Отказаться можно через --no-santa.'
    m_macNoSanta='Santa не устанавливается.'
    m_macProfile='Профиль, выключающий безопасный DNS в браузерах, откроется для вашего одобрения.'
    m_recovery='Если что-то пойдёт не так, эта команда сразу вернёт DNS:'
    m_askInstall='Установить Extra Blocker %s?'
    m_cancelled='Отменено, ничего не изменилось.'
    m_needAdmin='Ваша учётная запись не администратор, поэтому нужны имя и пароль администратора.'
    m_fetching='Загрузка %s'
    m_badSum='%s не совпадает с SHA256SUMS, остановка.'
    m_planOK='Пакет совпадает. Без --plan он устанавливается от имени администратора командой'
    m_planNoSanta='и без Santa.'
    m_failed='Установка не удалась. Журнал в /var/log/install.log.'
    m_done='Extra Blocker установлен, служба работает.'
    m_approveIntro='Две вещи требуют вашего одобрения в Системных настройках, потому что macOS не позволяет установщику сделать их:'
    m_approveProfile='Профиль, выключающий безопасный DNS в браузерах. Он находится в разделе Конфиденциальность и безопасность, Профили, а в новых macOS в разделе Основные, Управление устройством.'
    m_approveSanta='Santa, если он установлен. Разрешите системное расширение Santa в разделе Конфиденциальность и безопасность в macOS 14 или в разделе Основные, Объекты входа и расширения в новых macOS. Затем включите com.northpolesec.santa.daemon в разделе Конфиденциальность и безопасность, Доступ к диску. До тех пор приложения закрываются только раз в минуту и между этим их можно снова открыть.'
    m_appInApps='Приложение Extra Blocker находится в Программах. В разделе Приложения оно показывает, ждёт ли ещё Santa.'
    m_notFound='Не удаётся найти extrablocker и extrablockerd в %s'
    m_sumsLack='В SHA256SUMS нет %s'
    m_noSumsFile='У пакета с %s нет SHA256SUMS, остановка.'
    m_unchecked='Примечание: в %s нет SHA256SUMS, программы не проверяются.'
    m_sudo='Для установки нужен администратор. sudo спросит пароль.'
    m_notAdminHint='Если ваша учётная запись не администратор: %s'
}
texts_ur() { # Urdu
    m_cpu='نامعلوم پروسیسر: %s'
    m_os='یہ اسکرپٹ macOS اور Linux کے لیے ہے۔ Windows پر install.ps1 استعمال کریں'
    m_fromNeeds='--from کو ایک فولڈر چاہیے'
    m_langNeeds='--lang کو ایک زبان چاہیے، جیسے --lang de'
    m_yesno='[y/N]'
    m_yes='y ہاں'
    m_adminName='کسی ایڈمنسٹریٹر کا نام: '
    m_noAccount='%s نام کا کوئی اکاؤنٹ نہیں۔'
    m_notAdmin='%s اس کمپیوٹر پر ایڈمنسٹریٹر نہیں ہے۔'
    m_password='%s کا پاس ورڈ: '
    m_loginFailed='%s کے طور پر سائن ان نہیں ہو سکا۔ پاس ورڈ غلط ہے؟'
    m_fetchFrom='%s سے Extra Blocker ڈاؤن لوڈ ہو رہا ہے'
    m_noSums='%s سے SHA256SUMS ڈاؤن لوڈ نہیں ہو سکا'
    m_noPackage='%s پر SHA256SUMS میں %s کے لیے کوئی پیکیج نہیں'
    m_macTitle='macOS کے لیے Extra Blocker %s'
    m_macPrograms='پروگرام extrablocker اور extrablockerd /usr/local/bin میں جاتے ہیں، اور ایپ ایپلیکیشنز میں۔'
    m_macService='سروس کمپیوٹر کا DNS بنتی ہے، لیکن صرف ہیلتھ چیک کا جواب دینے کے بعد۔ پرانی DNS سیٹنگز پہلے محفوظ کی جاتی ہیں۔'
    m_macSanta='اگر کمپیوٹر پر macOS 14 یا نیا ہو اور پہلے سے وہی یا نیا Santa نہ ہو تو North Pole Security کا Santa انسٹال ہوتا ہے۔ Santa آپ کی فہرستوں کی ایپس کو شروع ہونے سے روکتا ہے۔ --no-santa سے اسے چھوڑ دیں۔'
    m_macNoSanta='Santa انسٹال نہیں ہوتا۔'
    m_macProfile='براؤزرز میں محفوظ DNS بند کرنے والی ایک پروفائل آپ کی منظوری کے لیے کھلتی ہے۔'
    m_recovery='اگر کچھ غلط ہو تو یہ کمانڈ فوراً DNS واپس دیتا ہے:'
    m_askInstall='Extra Blocker %s انسٹال کریں؟'
    m_cancelled='منسوخ کیا، کچھ نہیں بدلا۔'
    m_needAdmin='آپ کا اکاؤنٹ ایڈمنسٹریٹر نہیں، اس لیے کسی ایڈمنسٹریٹر کا نام اور پاس ورڈ چاہیے۔'
    m_fetching='%s ڈاؤن لوڈ ہو رہا ہے'
    m_badSum='%s SHA256SUMS سے نہیں ملتا، روکا جا رہا ہے۔'
    m_planOK='پیکیج ملتا ہے۔ --plan کے بغیر یہ ایڈمنسٹریٹر کے طور پر اس سے انسٹال ہوتا ہے'
    m_planNoSanta='اور Santa کے بغیر۔'
    m_failed='انسٹالیشن ناکام ہو گئی۔ لاگ /var/log/install.log میں ہے۔'
    m_done='Extra Blocker انسٹال ہو گیا ہے اور سروس چل رہی ہے۔'
    m_approveIntro='دو چیزوں کے لیے سسٹم سیٹنگز میں آپ کی منظوری چاہیے، کیونکہ macOS کسی انسٹالر کو یہ کرنے نہیں دیتا:'
    m_approveProfile='براؤزرز میں محفوظ DNS بند کرنے والی پروفائل۔ یہ رازداری اور سلامتی، پروفائلز میں ہے، یا نئے macOS میں عام، ڈیوائس مینجمنٹ میں۔'
    m_approveSanta='Santa، اگر انسٹال ہوا ہو۔ macOS 14 میں رازداری اور سلامتی میں، یا نئے macOS میں عام، لاگ ان آئٹمز اور ایکسٹینشنز میں Santa کے سسٹم ایکسٹینشن کی اجازت دیں۔ پھر رازداری اور سلامتی، مکمل ڈسک رسائی میں com.northpolesec.santa.daemon چالو کریں۔ تب تک ایپس صرف ہر منٹ میں ایک بار بند ہوتی ہیں اور بیچ میں دوبارہ کھولی جا سکتی ہیں۔'
    m_appInApps='Extra Blocker ایپ ایپلیکیشنز میں ہے۔ ایپس والے حصے میں یہ دکھاتی ہے کہ Santa ابھی انتظار کر رہا ہے یا نہیں۔'
    m_notFound='%s میں extrablocker اور extrablockerd نہیں ملے'
    m_sumsLack='SHA256SUMS میں %s نہیں ہے'
    m_noSumsFile='%s سے آنے والے پیکیج میں SHA256SUMS نہیں، روکا جا رہا ہے۔'
    m_unchecked='نوٹ: %s میں SHA256SUMS نہیں، پروگرام جانچے نہیں جاتے۔'
    m_sudo='انسٹالیشن کے لیے ایڈمنسٹریٹر چاہیے۔ sudo پاس ورڈ پوچھے گا۔'
    m_notAdminHint='اگر آپ کا اکاؤنٹ ایڈمنسٹریٹر نہیں: %s'
}
texts_id() { # Indonesian
    m_cpu='Prosesor tidak dikenal: %s'
    m_os='Skrip ini untuk macOS dan Linux. Di Windows, pakai install.ps1'
    m_fromNeeds='--from memerlukan folder'
    m_langNeeds='--lang memerlukan bahasa, misalnya --lang de'
    m_yesno='[y/N]'
    m_yes='y ya'
    m_adminName='Nama administrator: '
    m_noAccount='Tidak ada akun bernama %s.'
    m_notAdmin='%s bukan administrator di komputer ini.'
    m_password='Kata sandi untuk %s: '
    m_loginFailed='Tidak bisa masuk sebagai %s. Kata sandi salah?'
    m_fetchFrom='Mengunduh Extra Blocker dari %s'
    m_noSums='Tidak bisa mengunduh SHA256SUMS dari %s'
    m_noPackage='SHA256SUMS di %s tidak punya paket untuk %s'
    m_macTitle='Extra Blocker %s untuk macOS'
    m_macPrograms='Program extrablocker dan extrablockerd masuk ke /usr/local/bin, dan aplikasinya ke Aplikasi.'
    m_macService='Layanan menjadi DNS komputer, tetapi hanya setelah menjawab pemeriksaan kesehatan. Pengaturan DNS lama disimpan lebih dulu.'
    m_macSanta='Santa dari North Pole Security dipasang jika komputer memakai macOS 14 atau yang lebih baru dan belum punya Santa yang sama atau lebih baru. Santa mencegah aplikasi dalam daftar Anda terbuka. Lewati dengan --no-santa.'
    m_macNoSanta='Santa tidak dipasang.'
    m_macProfile='Profil yang mematikan DNS aman di browser terbuka untuk Anda setujui.'
    m_recovery='Kalau ada yang salah, perintah ini langsung mengembalikan DNS:'
    m_askInstall='Pasang Extra Blocker %s?'
    m_cancelled='Dibatalkan, tidak ada yang diubah.'
    m_needAdmin='Akun Anda bukan administrator, jadi diperlukan nama dan kata sandi seorang administrator.'
    m_fetching='Mengunduh %s'
    m_badSum='%s tidak cocok dengan SHA256SUMS, berhenti.'
    m_planOK='Paket cocok. Tanpa --plan paket dipasang sebagai administrator dengan'
    m_planNoSanta='dan tanpa Santa.'
    m_failed='Pemasangan gagal. Lognya ada di /var/log/install.log.'
    m_done='Extra Blocker sudah terpasang dan layanannya berjalan.'
    m_approveIntro='Dua hal perlu persetujuan Anda di Pengaturan Sistem, karena macOS tidak mengizinkan pemasang melakukannya:'
    m_approveProfile='Profil yang mematikan DNS aman di browser. Ada di Privasi & Keamanan, Profil, atau di macOS yang lebih baru di Umum, Manajemen Perangkat.'
    m_approveSanta='Santa, jika dipasang. Izinkan ekstensi sistem dari Santa di Privasi & Keamanan pada macOS 14, atau di Umum, Item Masuk & Ekstensi pada macOS yang lebih baru. Lalu nyalakan com.northpolesec.santa.daemon di Privasi & Keamanan, Akses Disk Penuh. Sampai saat itu aplikasi hanya ditutup sekali per menit dan bisa dibuka lagi di antaranya.'
    m_appInApps='Aplikasi Extra Blocker ada di Aplikasi. Di bagian Aplikasi, ia menunjukkan apakah Santa masih menunggu.'
    m_notFound='Tidak menemukan extrablocker dan extrablockerd di %s'
    m_sumsLack='SHA256SUMS tidak memuat %s'
    m_noSumsFile='Paket dari %s tidak punya SHA256SUMS, berhenti.'
    m_unchecked='Catatan: tidak ada SHA256SUMS di %s, program tidak diperiksa.'
    m_sudo='Pemasangan memerlukan administrator. sudo menanyakan kata sandinya.'
    m_notAdminHint='Jika akun Anda bukan administrator: %s'
}
texts_de() { # German
    m_cpu='Unbekannter Prozessor: %s'
    m_os='Dieses Skript ist für macOS und Linux. Unter Windows nimm install.ps1'
    m_fromNeeds='--from braucht einen Ordner'
    m_langNeeds='--lang braucht eine Sprache, zum Beispiel --lang de'
    m_yesno='[j/N]'
    m_yes='j ja'
    m_adminName='Name eines Administrators: '
    m_noAccount='Es gibt kein Konto namens %s.'
    m_notAdmin='%s ist auf diesem Computer kein Administrator.'
    m_password='Passwort für %s: '
    m_loginFailed='Anmeldung als %s fehlgeschlagen. Falsches Passwort?'
    m_fetchFrom='Extra Blocker wird von %s geladen'
    m_noSums='SHA256SUMS ließ sich nicht von %s laden'
    m_noPackage='SHA256SUMS bei %s hat kein Paket für %s'
    m_macTitle='Extra Blocker %s für macOS'
    m_macPrograms='Die Programme extrablocker und extrablockerd kommen nach /usr/local/bin und die App in Programme.'
    m_macService='Der Dienst wird das DNS des Computers, aber erst, wenn er auf eine Gesundheitsprüfung geantwortet hat. Die alten DNS-Einstellungen werden vorher gesichert.'
    m_macSanta='Santa von North Pole Security wird installiert, wenn der Computer macOS 14 oder neuer hat und nicht schon dasselbe oder ein neueres Santa. Santa hindert die Apps in deinen Listen am Starten. Lass es mit --no-santa weg.'
    m_macNoSanta='Santa wird nicht installiert.'
    m_macProfile='Ein Profil, das sicheres DNS in den Browsern ausschaltet, öffnet sich zu deiner Zustimmung.'
    m_recovery='Wenn etwas schiefgeht, gibt dieser Befehl das DNS sofort zurück:'
    m_askInstall='Extra Blocker %s installieren?'
    m_cancelled='Abgebrochen, nichts wurde geändert.'
    m_needAdmin='Dein Konto ist kein Administrator, also braucht es Namen und Passwort eines Administrators.'
    m_fetching='%s wird geladen'
    m_badSum='%s passt nicht zu SHA256SUMS, Abbruch.'
    m_planOK='Das Paket passt. Ohne --plan wird es als Administrator installiert mit'
    m_planNoSanta='und ohne Santa.'
    m_failed='Die Installation ist fehlgeschlagen. Das Protokoll liegt in /var/log/install.log.'
    m_done='Extra Blocker ist installiert und der Dienst läuft.'
    m_approveIntro='Zwei Dinge brauchen deine Zustimmung in den Systemeinstellungen, weil macOS sie keinem Installationsprogramm erlaubt:'
    m_approveProfile='Das Profil, das sicheres DNS in den Browsern ausschaltet. Es liegt unter Datenschutz & Sicherheit, Profile, oder in neuerem macOS unter Allgemein, Geräteverwaltung.'
    m_approveSanta='Santa, falls es installiert wurde. Erlaube die Systemerweiterung von Santa unter Datenschutz & Sicherheit in macOS 14, oder unter Allgemein, Anmeldeobjekte & Erweiterungen in neuerem macOS. Schalte dann com.northpolesec.santa.daemon unter Datenschutz & Sicherheit, Festplattenvollzugriff ein. Bis dahin werden die Apps nur einmal pro Minute geschlossen und lassen sich dazwischen wieder starten.'
    m_appInApps='Die App Extra Blocker liegt in Programme. Unter Apps zeigt sie, ob Santa noch wartet.'
    m_notFound='extrablocker und extrablockerd sind nicht in %s'
    m_sumsLack='In SHA256SUMS fehlt %s'
    m_noSumsFile='Das Paket von %s hat keine SHA256SUMS, Abbruch.'
    m_unchecked='Hinweis: keine SHA256SUMS in %s, die Programme werden nicht geprüft.'
    m_sudo='Die Installation braucht einen Administrator. sudo fragt nach dem Passwort.'
    m_notAdminHint='Wenn dein Konto kein Administrator ist: %s'
}
texts_ja() { # Japanese
    m_cpu='不明なプロセッサ: %s'
    m_os='このスクリプトは macOS と Linux 用です。Windows では install.ps1 を使ってください'
    m_fromNeeds='--from にはフォルダが必要です'
    m_langNeeds='--lang には言語が必要です。たとえば --lang de'
    m_yesno='[y/N]'
    m_yes='y はい'
    m_adminName='管理者の名前: '
    m_noAccount='%s というアカウントはありません。'
    m_notAdmin='%s はこのコンピュータの管理者ではありません。'
    m_password='%s のパスワード: '
    m_loginFailed='%s としてログインできませんでした。パスワードが違いますか？'
    m_fetchFrom='%s から Extra Blocker をダウンロードしています'
    m_noSums='%s から SHA256SUMS をダウンロードできませんでした'
    m_noPackage='%s の SHA256SUMS に %s 用のパッケージがありません'
    m_macTitle='macOS 用 Extra Blocker %s'
    m_macPrograms='プログラム extrablocker と extrablockerd は /usr/local/bin に、アプリは「アプリケーション」に入ります。'
    m_macService='サービスがコンピュータの DNS になりますが、ヘルスチェックに答えてからです。古い DNS 設定は先に保存されます。'
    m_macSanta='コンピュータが macOS 14 以降で、同じかより新しい Santa がまだなければ、North Pole Security の Santa をインストールします。Santa はリストのアプリの起動を止めます。--no-santa で外せます。'
    m_macNoSanta='Santa はインストールしません。'
    m_macProfile='ブラウザのセキュア DNS をオフにするプロファイルが、承認のために開きます。'
    m_recovery='問題が起きたら、このコマンドですぐに DNS が元に戻ります:'
    m_askInstall='Extra Blocker %s をインストールしますか？'
    m_cancelled='取り消しました。何も変わっていません。'
    m_needAdmin='あなたのアカウントは管理者ではないため、管理者の名前とパスワードが必要です。'
    m_fetching='%s をダウンロードしています'
    m_badSum='%s は SHA256SUMS と一致しません。中止します。'
    m_planOK='パッケージは一致しています。--plan なしでは次のように管理者としてインストールされます'
    m_planNoSanta='Santa なしで。'
    m_failed='インストールに失敗しました。ログは /var/log/install.log にあります。'
    m_done='Extra Blocker をインストールし、サービスが動いています。'
    m_approveIntro='macOS はインストーラにさせないため、二つのことをシステム設定であなたが承認する必要があります:'
    m_approveProfile='ブラウザのセキュア DNS をオフにするプロファイル。「プライバシーとセキュリティ」の「プロファイル」、新しい macOS では「一般」の「デバイス管理」にあります。'
    m_approveSanta='Santa、インストールされた場合。macOS 14 では「プライバシーとセキュリティ」で、新しい macOS では「一般」の「ログイン項目と機能拡張」で、Santa のシステム拡張を許可してください。次に「プライバシーとセキュリティ」の「フルディスクアクセス」で com.northpolesec.santa.daemon をオンにしてください。それまでアプリは1分ごとにしか終了されず、その間に再び開くことができます。'
    m_appInApps='Extra Blocker アプリは「アプリケーション」にあります。「アプリ」で Santa がまだ待っているかを表示します。'
    m_notFound='%s に extrablocker と extrablockerd が見つかりません'
    m_sumsLack='SHA256SUMS に %s がありません'
    m_noSumsFile='%s からのパッケージに SHA256SUMS がありません。中止します。'
    m_unchecked='注意: %s に SHA256SUMS がないため、プログラムは確認されません。'
    m_sudo='インストールには管理者が必要です。sudo がパスワードを尋ねます。'
    m_notAdminHint='アカウントが管理者でない場合: %s'
}
texts_tr() { # Turkish
    m_cpu='Bilinmeyen işlemci: %s'
    m_os='Bu betik macOS ve Linux içindir. Windows'\''ta install.ps1 kullanın'
    m_fromNeeds='--from bir klasör ister'
    m_langNeeds='--lang bir dil ister, örneğin --lang de'
    m_yesno='[e/H]'
    m_yes='e evet'
    m_adminName='Bir yöneticinin adı: '
    m_noAccount='%s adında bir hesap yok.'
    m_notAdmin='%s bu bilgisayarda yönetici değil.'
    m_password='%s için parola: '
    m_loginFailed='%s olarak oturum açılamadı. Parola yanlış mı?'
    m_fetchFrom='Extra Blocker %s adresinden indiriliyor'
    m_noSums='SHA256SUMS %s adresinden indirilemedi'
    m_noPackage='%s adresindeki SHA256SUMS içinde %s için paket yok'
    m_macTitle='macOS için Extra Blocker %s'
    m_macPrograms='extrablocker ve extrablockerd programları /usr/local/bin içine, uygulama da Uygulamalar'\''a konur.'
    m_macService='Hizmet bilgisayarın DNS'\''i olur, ama yalnızca bir sağlık denetimini yanıtladıktan sonra. Eski DNS ayarları önceden kaydedilir.'
    m_macSanta='Bilgisayarda macOS 14 ya da sonrası varsa ve aynı ya da daha yeni bir Santa yoksa North Pole Security'\''nin Santa'\''sı kurulur. Santa, listelerinizdeki uygulamaların açılmasını engeller. --no-santa ile dışarıda bırakın.'
    m_macNoSanta='Santa kurulmaz.'
    m_macProfile='Tarayıcılarda güvenli DNS'\''i kapatan bir profil onayınız için açılır.'
    m_recovery='Bir şey ters giderse bu komut DNS'\''i hemen geri verir:'
    m_askInstall='Extra Blocker %s kurulsun mu?'
    m_cancelled='İptal edildi, hiçbir şey değişmedi.'
    m_needAdmin='Hesabınız yönetici değil, bu yüzden bir yöneticinin adı ve parolası gerekiyor.'
    m_fetching='%s indiriliyor'
    m_badSum='%s SHA256SUMS ile uyuşmuyor, durduruluyor.'
    m_planOK='Paket uyuşuyor. --plan olmadan yönetici olarak şununla kurulur'
    m_planNoSanta='ve Santa olmadan.'
    m_failed='Kurulum başarısız oldu. Günlük /var/log/install.log içinde.'
    m_done='Extra Blocker kuruldu ve hizmet çalışıyor.'
    m_approveIntro='İki şey Sistem Ayarları'\''nda onayınızı ister, çünkü macOS bunları bir kurulum programına yaptırmaz:'
    m_approveProfile='Tarayıcılarda güvenli DNS'\''i kapatan profil. Gizlilik ve Güvenlik, Profiller altında ya da yeni macOS'\''ta Genel, Aygıt Yönetimi altındadır.'
    m_approveSanta='Santa, kurulduysa. Santa'\''nın sistem genişletmesine macOS 14'\''te Gizlilik ve Güvenlik altında, yeni macOS'\''ta Genel, Giriş Öğeleri ve Uzantılar altında izin verin. Sonra Gizlilik ve Güvenlik, Tam Disk Erişimi altında com.northpolesec.santa.daemon'\''u açın. O zamana kadar uygulamalar yalnızca dakikada bir kapatılır ve arada yeniden açılabilir.'
    m_appInApps='Extra Blocker uygulaması Uygulamalar'\''da. Uygulamalar bölümünde Santa'\''nın hâlâ bekleyip beklemediğini gösterir.'
    m_notFound='%s içinde extrablocker ve extrablockerd bulunamıyor'
    m_sumsLack='SHA256SUMS içinde %s eksik'
    m_noSumsFile='%s adresinden gelen pakette SHA256SUMS yok, durduruluyor.'
    m_unchecked='Not: %s içinde SHA256SUMS yok, programlar denetlenmiyor.'
    m_sudo='Kurulum için yönetici gerekir. sudo parolayı soracak.'
    m_notAdminHint='Hesabınız yönetici değilse: %s'
}
texts_sv() { # Swedish
    m_cpu='Okänd processor: %s'
    m_os='Det här skriptet gäller macOS och Linux. På Windows: install.ps1'
    m_fromNeeds='--from behöver en mapp'
    m_langNeeds='--lang behöver ett språk, till exempel --lang de'
    m_yesno='[j/N]'
    m_yes='j ja'
    m_adminName='Användarnamn för en administratör: '
    m_noAccount='Det finns inget konto som heter %s.'
    m_notAdmin='%s är inte administratör på den här datorn.'
    m_password='Lösenord för %s: '
    m_loginFailed='Det gick inte att logga in som %s. Fel lösenord?'
    m_fetchFrom='Hämtar Extra Blocker från %s'
    m_noSums='Kunde inte hämta SHA256SUMS från %s'
    m_noPackage='SHA256SUMS hos %s har inget paket för %s'
    m_macTitle='Extra Blocker %s för macOS'
    m_macPrograms='Programmen extrablocker och extrablockerd läggs i /usr/local/bin och appen i Program.'
    m_macService='Tjänsten blir datorns DNS, men först när den har svarat på en hälsokontroll. De gamla DNS-inställningarna sparas innan.'
    m_macSanta='Santa från North Pole Security installeras, om datorn har macOS 14 eller senare och inte redan har samma eller en nyare Santa. Santa hindrar apparna i dina listor från att starta. Välj bort det med --no-santa.'
    m_macNoSanta='Santa installeras inte.'
    m_macProfile='En profil som stänger av säker DNS i webbläsarna öppnas för ditt godkännande.'
    m_recovery='Om något går fel ger det här kommandot tillbaka DNS direkt:'
    m_askInstall='Installera Extra Blocker %s?'
    m_cancelled='Avbrutet, inget har ändrats.'
    m_needAdmin='Ditt konto är inte administratör, så det behövs en administratörs användarnamn och lösenord.'
    m_fetching='Hämtar %s'
    m_badSum='%s stämmer inte med SHA256SUMS, avbryter.'
    m_planOK='Paketet stämmer. Utan --plan installeras det som administratör med'
    m_planNoSanta='och utan Santa.'
    m_failed='Installationen misslyckades. Loggen finns i /var/log/install.log.'
    m_done='Extra Blocker är installerat och tjänsten är igång.'
    m_approveIntro='Två saker kräver ditt godkännande i Systeminställningar, eftersom macOS inte låter ett installationsprogram göra dem:'
    m_approveProfile='Profilen som stänger av säker DNS i webbläsarna. Den finns under Integritet och säkerhet, Profiler, eller i nyare macOS under Allmänt, Enhetshantering.'
    m_approveSanta='Santa, om det installerades. Tillåt systemtillägget från Santa under Integritet och säkerhet i macOS 14, eller under Allmänt, Inloggningsobjekt och tillägg i nyare macOS. Slå sedan på com.northpolesec.santa.daemon under Integritet och säkerhet, Fullständig skivåtkomst. Tills dess stängs apparna bara en gång i minuten och kan startas igen däremellan.'
    m_appInApps='Appen Extra Blocker finns i Program. Under Appar visar den om Santa fortfarande väntar.'
    m_notFound='Hittar inte extrablocker och extrablockerd i %s'
    m_sumsLack='SHA256SUMS saknar %s'
    m_noSumsFile='Paketet från %s har ingen SHA256SUMS, avbryter.'
    m_unchecked='Obs: ingen SHA256SUMS i %s, programmen kontrolleras inte.'
    m_sudo='Installationen kräver en administratör. sudo frågar efter lösenordet.'
    m_notAdminHint='Om ditt konto inte är administratör: %s'
}
texts_en
case "$lang" in
    zh) texts_zh ;;
    hi) texts_hi ;;
    es) texts_es ;;
    fr) texts_fr ;;
    ar) texts_ar ;;
    bn) texts_bn ;;
    pt) texts_pt ;;
    ru) texts_ru ;;
    ur) texts_ur ;;
    id) texts_id ;;
    de) texts_de ;;
    ja) texts_ja ;;
    tr) texts_tr ;;
    sv) texts_sv ;;
esac

# say prints a text with its %s filled in, and a newline.
say() {
    fmt=$1
    shift
    # shellcheck disable=SC2059
    printf "$fmt\n" "$@"
}

# bullet prints a text as a point of a list.
bullet() { printf '  • %s\n' "$1"; }

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) say "$m_cpu" "$(uname -m)" >&2; exit 1 ;;
esac
case "$os" in
    darwin | linux) ;;
    *) say "$m_os" >&2; exit 1 ;;
esac

from=""
pass=""
plan=no
yes=no
santa=yes
how=""
admin=""
password=""
while [ $# -gt 0 ]; do
    case "$1" in
        --from)
            if [ $# -lt 2 ]; then say "$m_fromNeeds" >&2; exit 1; fi
            from="$2"; shift 2; continue ;;
        --lang)
            if [ $# -lt 2 ]; then say "$m_langNeeds" >&2; exit 1; fi
            shift 2; continue ;;
        --lang=*) shift; continue ;;
        --plan) plan=yes ;;
        --yes) yes=yes ;;
        --no-santa) santa=no ;;
    esac
    pass="$pass $1"
    shift
done

# Run from a file (sh install.sh) or through a pipe (curl ... | sh)?
self=""
case "$0" in
    *install.sh) if [ -f "$0" ]; then self="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"; fi ;;
esac

# The questions need the keyboard even when this script came through a pipe. With no
# terminal at all every question is answered no, unless --yes.
if [ -t 0 ]; then
    tty=/dev/stdin
elif (exec </dev/tty) 2>/dev/null; then
    tty=/dev/tty
else
    tty=/dev/null
fi

has_programs() {
    { [ -f "$1/extrablocker-$os-$arch" ] || [ -f "$1/extrablocker" ]; } &&
        { [ -f "$1/extrablockerd-$os-$arch" ] || [ -f "$1/extrablockerd" ]; }
}

sha_check() { # the lines on stdin, checked inside the folder $1
    if command -v sha256sum >/dev/null 2>&1; then
        (cd "$1" && sha256sum -c -)
    else
        (cd "$1" && shasum -a 256 -c -)
    fi
}

# ask asks a yes or no question. The language's own words for yes count, and so do
# y and yes.
ask() {
    if [ "$yes" = yes ]; then return 0; fi
    printf '%s %s ' "$1" "$m_yesno"
    answer=""
    read -r answer <"$tty" || answer=""
    answer=$(printf '%s' "$answer" | tr '[:upper:]' '[:lower:]')
    for word in $m_yes y yes; do
        if [ "$answer" = "$word" ]; then return 0; fi
    done
    return 1
}

# An AppleScript string with the text in $1.
as_string() {
    printf '"%s"' "$(printf '%s' "$1" | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g')"
}

# The AppleScript that runs its arguments as root with $admin's name and password.
admin_script() {
    printf '%s\n' \
        'on run argv' \
        '    set cmd to ""' \
        '    repeat with a in argv' \
        '        set cmd to cmd & quoted form of (a as text) & " "' \
        '    end repeat' \
        "    do shell script cmd user name $(as_string "$admin") password $(as_string "$password") with administrator privileges without altering line endings" \
        'end run'
}

# Runs a command as root with an administrator's name and password, through macOS's
# own authorization. The password only passes through pipes, never a file or a
# command line that others could read.
as_admin() {
    admin_script | /usr/bin/osascript - "$@"
}

# For an account that is not an administrator: asks for an administrator's name and
# then the password, and checks them before anything is fetched.
ask_admin() {
    tries=0
    while :; do
        printf '%s' "$m_adminName"
        admin=""
        IFS= read -r admin <"$tty" || admin=""
        if [ -z "$admin" ]; then return 1; fi
        if ! id "$admin" >/dev/null 2>&1; then
            say "$m_noAccount" "$admin"
        elif ! id -Gn "$admin" | tr ' ' '\n' | grep -qx admin; then
            say "$m_notAdmin" "$admin"
        else
            break
        fi
        tries=$((tries + 1))
        if [ "$tries" -ge 3 ]; then return 1; fi
    done
    tries=0
    while :; do
        # shellcheck disable=SC2059
        printf "$m_password" "$admin"
        password=""
        stty -echo <"$tty" 2>/dev/null || true
        IFS= read -r password <"$tty" || password=""
        stty echo <"$tty" 2>/dev/null || true
        echo
        if [ -z "$password" ]; then return 1; fi
        if as_admin /usr/bin/true >/dev/null 2>&1; then return 0; fi
        say "$m_loginFailed" "$admin"
        tries=$((tries + 1))
        if [ "$tries" -ge 3 ]; then return 1; fi
    done
}

url=""
if [ -z "$from" ]; then
    if [ -n "${EXTRABLOCKER_URL:-}" ]; then
        url=${EXTRABLOCKER_URL%/}
    elif [ -n "$self" ] && has_programs "$(dirname "$self")"; then
        from=$(dirname "$self")
    else
        url=$release_url
    fi
fi

# The same line again, for an administrator's account.
web_line() {
    l="curl -fsSL $script_url |"
    if [ "$url" != "$release_url" ]; then l="$l EXTRABLOCKER_URL=$url"; fi
    l="$l sh"
    flags="$pass"
    if [ "$lang_given" = yes ]; then flags="$flags --lang $lang"; fi
    if [ -n "$flags" ]; then l="$l -s --$flags"; fi
    printf '%s' "$l"
}

if [ -n "$url" ]; then
    work=$(mktemp -d)
    # set -e holds in traps too, so the terminal reset may not stop the cleanup.
    trap 'stty echo <"$tty" 2>/dev/null || true; rm -rf "$work"' EXIT
    trap 'exit 130' INT TERM HUP
    fetch() { # file [progress]
        set -- "$1" "${2:-}" -fsSL
        if [ "$2" = progress ] && [ -t 2 ]; then set -- "$1" "$2" -fL --progress-bar; fi
        case "$url" in
            https://*) curl "$3" ${4:+"$4"} --proto '=https' --tlsv1.2 --retry 2 "$url/$1" -o "$work/$1" ;;
            *) curl "$3" ${4:+"$4"} --retry 2 "$url/$1" -o "$work/$1" ;;
        esac
    }
    say "$m_fetchFrom" "$url"
    if ! fetch SHA256SUMS; then
        say "$m_noSums" "$url" >&2
        exit 1
    fi
    case "$os" in
        darwin) want='macos\.pkg' ;;
        linux) want="linux-$arch\\.tar\\.gz" ;;
    esac
    sum=$(grep -E "^[0-9a-f]{64}  \\*?ExtraBlocker-[0-9][0-9A-Za-z.+_-]*-$want\$" "$work/SHA256SUMS" | head -n 1 || true)
    if [ -z "$sum" ]; then
        say "$m_noPackage" "$url" "$os/$arch" >&2
        exit 1
    fi
    name=${sum##* }
    name=${name#\*}
    version=$(printf '%s\n' "$name" | sed -E 's/^ExtraBlocker-(.*)-(macos\.pkg|linux-[a-z0-9]+\.tar\.gz)$/\1/')

    if [ "$os" = darwin ] && [ "$plan" = no ]; then
        echo
        say "$m_macTitle" "$version"
        echo
        bullet "$m_macPrograms"
        bullet "$m_macService"
        if [ "$santa" = yes ]; then
            bullet "$m_macSanta"
        else
            bullet "$m_macNoSanta"
        fi
        bullet "$m_macProfile"
        echo
        say "$m_recovery"
        echo "  sudo extrablocker stop"
        echo
        if [ "$(id -u)" -eq 0 ]; then
            how=root
        elif id -Gn | tr ' ' '\n' | grep -qx admin; then
            how=sudo
        else
            how=other
        fi
        # shellcheck disable=SC2059
        if ! ask "$(printf "$m_askInstall" "$version")"; then
            say "$m_cancelled"
            exit 1
        fi
        if [ "$how" = other ]; then
            say "$m_needAdmin"
            if ! ask_admin; then
                say "$m_cancelled"
                exit 1
            fi
        fi
    fi

    say "$m_fetching" "$name"
    fetch "$name" progress
    if ! printf '%s\n' "$sum" | sha_check "$work"; then
        say "$m_badSum" "$name" >&2
        exit 1
    fi

    if [ "$os" = linux ]; then
        tar -xzf "$work/$name" -C "$work"
        from="$work/${name%.tar.gz}"
    else
        set -- /usr/sbin/installer -pkg "$work/$name" -target /
        if [ "$santa" = no ]; then
            cat >"$work/without-santa.xml" <<'XML'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<array>
	<dict>
		<key>attributeSetting</key>
		<integer>0</integer>
		<key>choiceAttribute</key>
		<string>selected</string>
		<key>choiceIdentifier</key>
		<string>com.northpolesec.santa</string>
	</dict>
</array>
</plist>
XML
            set -- "$@" -applyChoiceChangesXML "$work/without-santa.xml"
        fi
        if [ "$plan" = yes ]; then
            say "$m_planOK"
            echo "  sudo installer -pkg $name -target /"
            if [ "$santa" = no ]; then say "$m_planNoSanta"; fi
            exit 0
        fi
        case "$how" in
            root) ok=yes; "$@" || ok=no ;;
            sudo) ok=yes; sudo "$@" || ok=no ;;
            *) ok=yes; as_admin "$@" || ok=no ;;
        esac
        password=""
        if [ "$ok" = no ]; then
            say "$m_failed" >&2
            exit 1
        fi
        echo
        say "$m_done"
        echo
        say "$m_approveIntro"
        bullet "$m_approveProfile"
        bullet "$m_approveSanta"
        echo
        say "$m_appInApps"
        echo
        say "$m_recovery"
        echo "  sudo extrablocker stop"
        exit 0
    fi
fi

cli="$from/extrablocker-$os-$arch"
[ -f "$cli" ] || cli="$from/extrablocker"
daemon="$from/extrablockerd-$os-$arch"
[ -f "$daemon" ] || daemon="$from/extrablockerd"
if [ ! -f "$cli" ] || [ ! -f "$daemon" ]; then
    say "$m_notFound" "$from" >&2
    exit 1
fi

# Both programs must be listed and match. A download without SHA256SUMS is refused.
if [ -f "$from/SHA256SUMS" ]; then
    names="$(basename "$cli")|$(basename "$daemon")"
    lines=$(grep -E "  \\*?($names)\$" "$from/SHA256SUMS" || true)
    if [ "$(printf '%s\n' "$lines" | grep -c .)" -ne 2 ]; then
        say "$m_sumsLack" "$names" >&2
        exit 1
    fi
    printf '%s\n' "$lines" | sha_check "$from"
elif [ -n "$url" ]; then
    say "$m_noSumsFile" "$url" >&2
    exit 1
else
    say "$m_unchecked" "$from"
fi
chmod +x "$cli" "$daemon"

case " $pass " in
    *" --plan "* | *" --root "*) as_admin=no ;;
    *) as_admin=yes ;;
esac
if [ "$(id -u)" -eq 0 ] || [ "$as_admin" = no ]; then
    # shellcheck disable=SC2086
    "$cli" install --from "$from" --lang "$lang" $pass <"$tty"
    exit
fi
say "$m_sudo"
if [ -n "$self" ] && [ -z "$url" ]; then
    say "$m_notAdminHint" "su <admin> -c 'sudo sh $self --from $from --lang $lang'"
else
    say "$m_notAdminHint" "su <admin> -c '$(web_line)'"
fi
# shellcheck disable=SC2086
sudo "$cli" install --from "$from" --lang "$lang" $pass <"$tty"
