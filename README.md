# Bundle Vice

## ⚠️ Read this first

> ## 🐞 Found a bug? I need you.
> **Without your reports, many bugs will never be found, so never fixed.**
>
> There are two of us on this project, Yasuyoshi and me, with the help of Claude, an AI. The mod cannot be perfect, and I know that a problem can show up with one game launcher and not with another: I cannot try everything. If something is seriously broken, I will do my best to release a fix fast.
>
> **A good report says:**
> 1. what you were doing just before
> 2. what happened, and what you expected
> 3. whether it happens every time
> 4. controller or keyboard, your game launcher, and a screenshot or video if you can
>
> The easiest way: **Bundle Vice Launcher > Help > Report a bug**. It adds the technical details for you. Or open an [issue](../../issues/new). Even a small detail matters, and one minute is enough.

**Your antivirus may react.** It can be a false positive, a warning about a file that does nothing wrong. Why it can happen:

- To add the apps, the mod loads files into the game while it runs. Some viruses use the same method, so antivirus tools are wary of it. Most mods of this kind have the same problem.
- Bundle Vice Launcher is new and not signed, because a signing certificate is not free. Windows may say "unknown publisher".
- When you play, a tiny file (`vice-maj.asi`) asks GitHub once for the number of the latest version, to tell you when an update is out. It sends nothing about you.
- With a keyboard and mouse, another one (`vice-souris.asi`) reads the mouse, only while one of our menus is open, and the few keys of the quick menu while it is open.
- `x3GPS.asi`, by Alexr03, works out better GPS routes.
- The launcher runs an install script and downloads updates of the mod from this page, which can also look suspicious.

What you can check: only download it from the [releases of this page](../../releases/latest). The launcher does not ask for administrator rights, and never asks for a password. Its source code is in the [launcher](launcher) folder, the one of these two files is in the download (`outils`), and the mod's scripts can be opened with Notepad. You can scan the files on [VirusTotal](https://www.virustotal.com). Never turn off your antivirus for this mod: if you have a doubt, don't install it, and send me the name of the alert in an [issue](../../issues/new).

## ⚠️ À lire d'abord

> ## 🐞 Un bug ? J'ai besoin de vous.
> **Sans vos retours, plein de bugs ne seront jamais trouvés, donc jamais corrigés.**
>
> Nous sommes deux sur ce projet, Yasuyoshi et moi, avec l'aide de Claude, une IA. Le mod ne peut pas être parfait, et je sais qu'un problème peut apparaître avec un lanceur du jeu et pas avec un autre : je ne peux pas tout essayer. Si quelque chose est vraiment cassé, je ferai de mon mieux pour sortir un correctif vite.
>
> **Un bon retour dit :**
> 1. ce que tu faisais juste avant
> 2. ce qui s'est passé, et ce que tu attendais
> 3. si ça recommence à chaque fois
> 4. manette ou clavier, ton lanceur du jeu, et une capture ou une vidéo si tu peux
>
> Le plus simple : **Bundle Vice Launcher > Aide > Signaler un bug**. Il ajoute les informations techniques pour toi. Sinon, ouvre une [issue](../../issues/new). Même un petit détail compte, et une minute suffit.

**Votre antivirus peut réagir.** Il peut s'agir d'un faux positif, une alerte sur un fichier qui ne fait rien de mal. Pourquoi cela peut arriver :

- Pour ajouter les applis, le mod charge des fichiers dans le jeu pendant qu'il tourne. Certains virus utilisent la même méthode, donc les antivirus s'en méfient. La plupart des mods de ce genre ont le même problème.
- Bundle Vice Launcher est nouveau et n'est pas signé, car un certificat de signature est payant. Windows peut afficher « éditeur inconnu ».
- Quand tu joues, un tout petit fichier (`vice-maj.asi`) demande une fois à GitHub le numéro de la dernière version, pour te dire quand une mise à jour est sortie. Il n'envoie rien sur toi.
- Au clavier et à la souris, un autre (`vice-souris.asi`) lit la souris, seulement pendant qu'un de nos menus est ouvert, et les quelques touches du menu rapide tant qu'il est ouvert.
- `x3GPS.asi`, par Alexr03, calcule de meilleurs trajets GPS.
- Le launcher lance un script d'installation et télécharge les mises à jour du mod depuis cette page, ce qui peut aussi paraître suspect.

Ce que vous pouvez vérifier : téléchargez-le seulement depuis les [versions de cette page](../../releases/latest). Le launcher ne demande pas les droits administrateur, et jamais de mot de passe. Son code source est dans le dossier [launcher](launcher), celui de ces deux fichiers est dans le téléchargement (`outils`), et les scripts du mod s'ouvrent avec le Bloc-notes. Vous pouvez analyser les fichiers sur [VirusTotal](https://www.virustotal.com). Ne désactivez jamais votre antivirus pour ce mod : si vous avez un doute, ne l'installez pas et envoyez-moi le nom de l'alerte dans une [issue](../../issues/new).

---

![Bundle Vice](images/01-cover.jpg)

**Eight phone apps that turn GTA VI story mode into a criminal and business life sim.**
Run a drug empire, buy property, collect cars, drive a taxi, play the market, fight for money or lose it all at the casino, straight from the in-game phone.

**Huit applis sur le téléphone du jeu, pour vivre une vraie vie de criminel et d'homme d'affaires dans le mode histoire de GTA VI.**

[🇬🇧 English](#-english) · [🇫🇷 Français](#-français) · [⬇️ Download / Télécharger](../../releases/latest)

> Offline story mode only. Unofficial and free. / Mode histoire hors ligne uniquement. Non officiel et gratuit.

---

## 🇬🇧 English

### New in 3.0.2

![New in 3.0.2](images/02-whats-new.jpg)

- 🏁 **Fair races.** Rivals no longer catch up by magic, in every race with a ranking. In the V app, Settings, pick one of three: fair, **fair catch-up** (they catch up with you, then go back to their real performance) or the original game.
- 🧭 **A GPS line that stays whole.** Smooth, even in turns. It also works in missions and activities, and turns pink for the game's own.
- 🏠 **Your houses lock.** Every house and garage you own is locked when the game starts, and locks again as soon as you walk away. In front of the door, hold D-pad left (or the left arrow) to open.
- 🔓 **Pick any lock.** One press of D-pad left in front of a locked door, and it opens. The game's own snap gun is also offered on many more doors.
- 🔫 **Weapons indoors.** You can draw your weapons inside buildings, outside missions. V app, Settings, to turn it off. Based on Kerosene's No Restricted Areas.
- 🧩 **Bonus mods in the launcher.** Special Weapons Buyable, Realistic Guns, Leonida Outfitters and Enhanced Gore: install, update or remove them, on the launcher you choose. They always come from their author's page.
- 🎮 **Mandy**, and **Suspect** with Suspect Native. The launcher now explains each game launcher in one sentence.
- 🌍 **The whole launcher is translated** into English, French, Spanish, Portuguese, Russian, Chinese and Turkish.

### How to start

1. Take out your phone and open the orange **V**.
2. Pick your difficulty, then follow the **first steps**: a taxi ride, a first sale, a car, a home, a fight. Each one pays.
3. Lost? In the V app, **Tutorial**, then **See the guides**.

![The quick menu](images/04-quick-menu.jpg)
![The new launcher](images/07-new-launcher.jpg)

### The apps

| App | What you can do |
| --- | --- |
| **Vice Empire** | Deal, cook in your labs, take over gang territory, hunt guarded targets, fence stolen jewelry, sell weapons, rob banks. Five levels, from street dealer to kingpin. |
| **Vice Imo** | Buy, rent out and sell more than 650 homes, garages and shops. Decorate them or turn them into hideouts. |
| **Vice Auto** | Buy new cars, or used ones that change every day. |
| **Vice Garage** | Store, track, repair, paint, insure and get your vehicles delivered. |
| **Casino & Activity** | Slots, blackjack, roulette, races, sports betting, real rounds of golf, and underground fights in three places. |
| **Vice Jobs** | Taxi, delivery, car return and bus lines, with real stops, tips and levels. |
| **Vice Stocks** | Shares in the brands of the game, with charts over one day, 7 days, 1 month and 3 months. |
| **Vice Crypto** | Buy rigs, mine the VCT, and exchange it for game money. By Yasuyoshi. |

All eight apps share the same money. The mod steps aside during story missions. A speedometer also shows up when you drive; you can turn it off in Vice Empire, Settings.

### What you need

- GTA VI, build **1.0.2.1**, played offline with **VODKA**, **LARP** (Larp More Better), **Coroq**, **Tequila**, **Darner**, **Mandy** or **Suspect** (Suspect Native only). On Tequila, leave "Experimental: Native PC renderer" off. With Larp More Better 0.9, use "Prepare to Play" and start the game once first.
- Windows. VISE and Kerosene are included, you don't need to install them yourself.

### Install

1. Download `Bundle-Vice.zip` from the [latest release](../../releases/latest).
2. Extract the **whole** zip into a folder, then close the game and its launcher.
3. Open `Bundle Vice Launcher.exe`, click **Install**, pick your game launcher and your language (English, French, Spanish, Brazilian Portuguese, Russian, Simplified Chinese, or Turkish, which is not finished).
4. Start the game and take out your phone. Open **Bundle Vice**, the orange icon with a V: everything is inside, with a tutorial.

> The launcher is not signed, so Windows may show an "unknown publisher" warning. If you would rather not run it, `INSTALLER - INSTALL.bat` does the same install.

### Update

Open `Bundle Vice Launcher.exe` from time to time: it tells you when a new version is out, and its **What's new** page says what changed. Click **Update**. Coming from 1.0 or 1.1? Extract the new zip into a new folder and install, with no need to remove the old version. Your progress is kept.

### Change game launcher

Vice Empire keeps its progress for each game launcher. Install on the new one, then open **Settings** in Bundle Vice Launcher to bring it over.

### Pause or uninstall

Bundle Vice Launcher, **Settings**: *Pause the bundle* or *Remove the bundle*. Your progress is kept.

### Start over

Bundle Vice Launcher, **Settings**, *Your mod save*: set it aside to bring it back later, or delete it. Then start the game, load your game and save it. Your game money, missions and inventory do not change.

### The game crashes with code 0xC0000409?

This one happens inside the graphics driver, probably when Windows runs short of memory: the game reserved about 33 GB on our test PC. Close your browser, update your graphics driver, lower the textures, and give Windows a larger page file. If it goes on, pause the bundle to compare, then [tell us](../../issues/new).

### Translate the mod

Bundle Vice Launcher, **Help**, then **Translate**: write the name of your language, fill in the file with Notepad, check it, send it. Without the launcher, use the `TRANSLATE - TRADUCTION` folder. The texts added in 3.0.2 are still in French: they are at the top of the file. Unfinished files are welcome, and you will be credited.

### Found a bug?

Bundle Vice Launcher, **Help**: **Troubleshoot** first, then **Report a bug**: it adds the technical details for you, without your Windows name. Without the launcher, run `BUG - RAPPORT - REPORT.bat` and attach `rapport-bug.txt` to a new [issue](../../issues).

### ❤️ Support the mod
The mod is free and will stay free: a donation unlocks nothing. I develop it with Yasuyoshi, and with Claude. I only have the Pro plan, and the mod uses a huge part of it. **All donations will go into development, so into this subscription**, to move forward and fix things faster. You don't have to: a good bug report helps me just as much.

[**Donate with PayPal**](https://www.paypal.com/donate/?hosted_button_id=QL7DS33CH5YCA)

---

## 🇫🇷 Français

### Nouveau dans la 3.0.2

- 🏁 **Des courses sans triche.** Les rivaux ne rattrapent plus par magie, dans toutes les courses avec un classement. Dans l'appli V, Réglages, trois choix : sans triche, **rattrapage loyal** (ils te rattrapent, puis reprennent leurs vraies performances) ou jeu d'origine.
- 🧭 **Une ligne GPS qui reste entière.** Fluide, même dans les virages. Elle marche aussi en mission et en activité, et passe au rose pour celles du jeu.
- 🏠 **Tes maisons se ferment à clé.** Toutes tes maisons et tes garages sont fermés au lancement du jeu, et se referment dès que tu t'éloignes. Devant la porte, maintiens flèche gauche pour ouvrir.
- 🔓 **Crochète n'importe quelle serrure.** Un appui sur flèche gauche devant une porte verrouillée, et elle s'ouvre. Le pistolet à pression du jeu est aussi proposé sur beaucoup plus de portes.
- 🔫 **Tes armes dans les intérieurs.** Tu peux les sortir dans les bâtiments, hors mission. Appli V, Réglages, pour couper. D'après « No Restricted Areas » de Kerosene.
- 🧩 **Des mods bonus dans le launcher.** Special Weapons Buyable, Realistic Guns, Leonida Outfitters et Enhanced Gore : installe-les, mets-les à jour ou retire-les, sur le lanceur de ton choix. Ils viennent toujours de la page de leur auteur.
- 🎮 **Mandy**, et **Suspect** avec Suspect Native. Le launcher explique maintenant chaque lanceur du jeu en une phrase.
- 🌍 **Le launcher est entièrement traduit** en français, anglais, espagnol, portugais, russe, chinois et turc.

### Comment commencer

1. Sors ton téléphone et ouvre le **V** orange.
2. Choisis ta difficulté, puis suis les **premiers pas** : une course de taxi, une première vente, une voiture, un logement, un combat. Chacun est payé.
3. Perdu ? Dans l'appli V, **Tuto**, puis **Voir les guides**.

### Les applis

| Appli | Ce que tu peux faire |
| --- | --- |
| **Vice Empire** | Dealer, cuisiner dans tes labos, prendre les quartiers des gangs, traquer des cibles gardées, écouler des bijoux volés, vendre des armes, braquer des banques. Cinq niveaux, de dealer de rue à baron. |
| **Vice Imo** | Acheter, louer et vendre plus de 650 logements, garages et commerces. Les décorer ou en faire des planques. |
| **Vice Auto** | Acheter des voitures neuves, ou d'occasion avec des annonces qui changent chaque jour. |
| **Vice Garage** | Ranger, retrouver, réparer, peindre, assurer et te faire livrer tes véhicules. |
| **Casino & Activity** | Machine à sous, blackjack, roulette, courses, paris sportifs, de vraies parties de golf, et des combats clandestins dans trois lieux. |
| **Vice Jobs** | Taxi, livraison, convoyage et lignes de bus, avec de vrais arrêts, des pourboires et des niveaux. |
| **Vice Bourse** | Des actions dans les marques du jeu, avec des graphiques sur un jour, 7 jours, 1 mois et 3 mois. |
| **Vice Crypto** | Acheter des stations, miner le VCT et l'échanger contre de l'argent du jeu. Par Yasuyoshi. |

Les huit applis partagent le même argent. Le mod s'efface pendant les missions de l'histoire. Un compteur de vitesse s'affiche aussi quand tu conduis ; il se coupe dans Vice Empire, page Réglages.

### Ce qu'il te faut

- GTA VI, version **1.0.2.1**, joué hors ligne avec **VODKA**, **LARP** (Larp More Better), **Coroq**, **Tequila**, **Darner**, **Mandy** ou **Suspect** (Suspect Native seulement). Sur Tequila, laisse « Experimental: Native PC renderer » désactivé. Avec Larp More Better 0.9, fais « Prepare to Play » et lance le jeu une fois avant.
- Windows. VISE et Kerosene sont inclus, tu n'as pas à les installer toi-même.

### Installation

1. Télécharge `Bundle-Vice.zip` dans la [dernière version](../../releases/latest).
2. Extrais **tout** le zip dans un dossier, puis ferme le jeu et son lanceur.
3. Ouvre `Bundle Vice Launcher.exe`, clique sur **Installer**, choisis ton lanceur de jeu et ta langue (français, anglais, espagnol, portugais du Brésil, russe, chinois simplifié, ou turc, qui n'est pas fini).
4. Lance le jeu et sors ton téléphone. Ouvre **Bundle Vice**, l'icône orange avec un V : tout est dedans, avec un tuto.

> Le launcher n'est pas signé : Windows peut afficher un avertissement « éditeur inconnu ». Si tu préfères ne pas l'utiliser, `INSTALLER - INSTALL.bat` fait la même installation.

### Mise à jour

Ouvre `Bundle Vice Launcher.exe` de temps en temps : il te dit quand une nouvelle version est sortie, et sa page **Nouveautés** explique ce qui change. Clique sur **Mettre à jour**. Tu viens de la 1.0 ou de la 1.1 ? Extrais le nouveau zip dans un nouveau dossier et installe, sans retirer l'ancienne version. Ta progression est gardée.

### Changer de lanceur de jeu

Vice Empire garde sa progression pour chaque lanceur du jeu. Installe sur le nouveau, puis ouvre **Réglages** dans Bundle Vice Launcher pour la reprendre.

### Mettre en pause ou désinstaller

Bundle Vice Launcher, **Réglages** : *Mettre le bundle en pause* ou *Retirer le bundle*. Ta progression est gardée.

### Recommencer à zéro

Bundle Vice Launcher, **Réglages**, *Ta sauvegarde du mod* : mets-la de côté pour la reprendre plus tard, ou supprime-la. Lance ensuite le jeu, charge ta partie et sauvegarde-la. Ton argent, tes missions et ton inventaire dans le jeu ne changent pas.

### Le jeu plante avec le code 0xC0000409 ?

Ce crash arrive dans le pilote de la carte graphique, sans doute quand Windows manque de mémoire : le jeu en réservait environ 33 Go sur notre PC de test. Ferme ton navigateur, mets à jour ton pilote graphique, baisse les textures, et donne plus de mémoire virtuelle à Windows. Si ça continue, mets le bundle en pause pour comparer, puis [dis-le-nous](../../issues/new).

### Traduire le mod

Bundle Vice Launcher, **Aide**, puis **Traduire** : écris le nom de ta langue, remplis le fichier avec le Bloc-notes, vérifie-le, envoie-le. Sans le launcher, prends le dossier `TRANSLATE - TRADUCTION`. Les textes ajoutés dans la 3.0.2 sont encore en français : ils sont en haut du fichier. Même incomplet, ton fichier est utile, et tu seras crédité.

### Un bug ?

Bundle Vice Launcher, **Aide** : **Dépannage** d'abord, puis **Signaler un bug** : il ajoute les informations techniques pour toi, sans ton nom Windows. Sans le launcher, lance `BUG - RAPPORT - REPORT.bat` et joins `rapport-bug.txt` à une nouvelle [issue](../../issues).

### ❤️ Soutenir le mod
Le mod est gratuit et le restera : un don ne débloque rien. Je le développe avec Yasuyoshi, et avec Claude. Je n'ai que l'abonnement Pro, et le mod en utilise énormément. **Tous les dons iront dans le développement, donc dans cet abonnement**, pour avancer et corriger plus vite. Rien ne t'y oblige : un bon retour de bug m'aide autant.

[**Faire un don avec PayPal**](https://www.paypal.com/donate/?hosted_button_id=QL7DS33CH5YCA)

---

## Credits / Crédits

Developed by **Vito98**, **Yasuyoshi** (co-developer) and **Claude** (Anthropic).
Développé par **Vito98**, **Yasuyoshi** (co-développeur) et **Claude** (Anthropic).

A huge thank you to the authors of the mods that inspired this bundle, or whose features it reuses.
Un grand merci aux auteurs des mods dont le bundle s'inspire, ou dont il réutilise des fonctionnalités :

letilav0 (VISE) · ACDevkit (Kerosene) · Ethan Aldrich (ViceHook) · Sylvester (VICEHUSTLING) · Yasuyoshi (Vice Imo, Vice Crypto, speedometer / compteur) · pictoe (Vice Living) · THUOT (Vente d'arme) · SIEMIPIER (Bank Heist Mod) · ADR821 (VC Network) · Leering (PandaMart) · AvixWinner (Open All Interiors) · GusM (AUTOVice) · Vadim Pavliukevich (Tee Time) · eyedeuh (Fight Club VI, with permission / avec son accord) · DurtyFree (GTA VI Data Dumps) · dazacode (phone-kit) · bagelshootingvertigo (vise-trailer) · Piixell (Palmshift) · gtadb.org · rage.tools · fbritoferreira (Open GTA 6 Map) · Alexr03 (x3GPS)

**3.0.2** : Hotline (NO RUBBERBANDING) · Glenn McClelland (Fair Races) · artinMirzay, ACDevkit, fxceless (No Restricted Areas)

**Translations / Traductions** : yukisleep (Русский) · GANK2022 (简体中文) · Saempty (Türkçe)

Full list: `CREDITS.txt`, in the download. / Liste complète : `CREDITS.txt`, dans le téléchargement.

## License / Licence

The bundle is free, and you can modify it. It brings together work under several licenses (MIT, GPL 3.0, CC BY 4.0, CC BY-NC 4.0, OFL): each part keeps its own, listed in `CREDITS.txt` and in the `licences` folder. **Selling it is not allowed.**

Le bundle est gratuit et modifiable. Il réunit des travaux sous plusieurs licences (MIT, GPL 3.0, CC BY 4.0, CC BY-NC 4.0, OFL) : chaque partie garde la sienne, indiquée dans `CREDITS.txt` et dans le dossier `licences`. **Il est interdit de le vendre.**

GTA VI belongs to Rockstar Games and Take-Two Interactive. This project is not affiliated with them.
GTA VI appartient à Rockstar Games et Take-Two Interactive. Ce projet n'a aucun lien avec eux.
