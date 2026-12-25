# Bundle Vice

## ⚠️ Read this first

**This version is not fully tested.** 2.0 adds a huge number of new things, and I have not had time to test everything. You may run into bugs: please [report everything you see](../../issues/new), even small things.

**Your antivirus may react.** It can be a false positive, a warning about a file that does nothing wrong. Why it can happen:

- To add the apps, the mod loads files into the game while it runs. Some viruses use the same method, so antivirus tools are wary of it. Most mods of this kind have the same problem.
- Bundle Vice Launcher is new and not signed, because a signing certificate is not free. Windows may say "unknown publisher".
- The launcher runs an install script and downloads updates of the mod from this page, which can also look suspicious.

What you can check: only download it from the [releases of this page](../../releases/latest). The launcher does not ask for administrator rights, and never asks for a password. Its source code is in the [launcher](launcher) folder, and the mod's scripts can be opened with Notepad. You can scan the files on [VirusTotal](https://www.virustotal.com). Never turn off your antivirus for this mod: if you have a doubt, don't install it, and send me the name of the alert in an [issue](../../issues/new).

## ⚠️ À lire d'abord

**Cette version n'est pas complètement testée.** La 2.0 ajoute énormément de nouveautés, et je n'ai pas eu le temps de tout tester. Vous pouvez tomber sur des bugs : [signalez tout ce que vous voyez](../../issues/new), même les petites choses.

**Votre antivirus peut réagir.** Il peut s'agir d'un faux positif, une alerte sur un fichier qui ne fait rien de mal. Pourquoi cela peut arriver :

- Pour ajouter les applis, le mod charge des fichiers dans le jeu pendant qu'il tourne. Certains virus utilisent la même méthode, donc les antivirus s'en méfient. La plupart des mods de ce genre ont le même problème.
- Bundle Vice Launcher est nouveau et n'est pas signé, car un certificat de signature est payant. Windows peut afficher « éditeur inconnu ».
- Le launcher lance un script d'installation et télécharge les mises à jour du mod depuis cette page, ce qui peut aussi paraître suspect.

Ce que vous pouvez vérifier : téléchargez-le seulement depuis les [versions de cette page](../../releases/latest). Le launcher ne demande pas les droits administrateur, et jamais de mot de passe. Son code source est dans le dossier [launcher](launcher), et les scripts du mod s'ouvrent avec le Bloc-notes. Vous pouvez analyser les fichiers sur [VirusTotal](https://www.virustotal.com). Ne désactivez jamais votre antivirus pour ce mod : si vous avez un doute, ne l'installez pas et envoyez-moi le nom de l'alerte dans une [issue](../../issues/new).

---

![Bundle Vice 2.0](images/01-cover.jpg)

**Seven phone apps that turn GTA VI story mode into a criminal and business life sim.**
Run a drug empire, buy property, collect cars, drive a taxi, play the market, fight for money or lose it all at the casino, straight from the in-game phone.

**Sept applis sur le téléphone du jeu, pour vivre une vraie vie de criminel et d'homme d'affaires dans le mode histoire de GTA VI.**

[🇬🇧 English](#-english) · [🇫🇷 Français](#-français) · [⬇️ Download / Télécharger](../../releases/latest)

> Offline story mode only. Unofficial and free. / Mode histoire hors ligne uniquement. Non officiel et gratuit.

---

## 🇬🇧 English

### The apps

| App | What you can do |
| --- | --- |
| **Vice Empire** | Deal, cook in your labs, take over gang territory, fulfil contracts, sell weapons, rob banks. Five levels, from street dealer to kingpin. |
| **Vice Imo** | Buy, rent out and sell more than 650 homes, garages and shops. Decorate them or turn them into hideouts. |
| **Vice Auto** | Buy new cars, or used ones that change every day. |
| **Vice Garage** | Store, track, repair, paint, insure and get your vehicles delivered. |
| **Casino & Activity** | Slots, blackjack, roulette, races, sports betting, real rounds of golf, and underground fights in three places. |
| **Vice Jobs** (new) | Taxi, delivery, car return and bus lines, with real stops, tips and levels. |
| **Vice Stocks** (new) | Shares, crypto, and your own coin to launch. |

All seven apps share the same money. The mod steps aside during story missions.

![The seven apps](images/02-seven-apps.jpg)

### What you need

- GTA VI, build **1.0.2.1**, played offline with **VODKA**, **LARP** (Larp More Better) or **Coroq**. **Tequila** is supported too, but not tested in game yet.
- Windows. VISE and Kerosene are included, you don't need to install them yourself.

### Install

1. Download `Bundle-Vice.zip` from the [latest release](../../releases/latest).
2. Extract the **whole** zip into a folder, then close the game and its launcher.
3. Open `Bundle Vice Launcher.exe`, click **Install**, pick your game launcher and your language (English, French, Spanish or Brazilian Portuguese).
4. Start the game and take out your phone. The apps come after the game's own, on pages 1 and 2: press Down to the last row, then once more.

> The launcher is not signed, so Windows may show an "unknown publisher" warning. If you would rather not run it, `INSTALLER - INSTALL.bat` does the same install.

![Install](images/14-install.jpg)

### Update

Open `Bundle Vice Launcher.exe` and click **Install or repair**. Coming from 1.0 or 1.1? Extract the new zip into a new folder and install, with no need to remove the old version. Your progress is kept.

### Change game launcher

Vice Empire keeps its progress for each game launcher. Install on the new one, then open **Settings** in Bundle Vice Launcher to bring it over.

### Pause or uninstall

Bundle Vice Launcher, **Settings**: *Pause the bundle* or *Remove the bundle*. Your progress is kept.

### Start over

Bundle Vice Launcher, **Settings**, *Your mod save*: set it aside to bring it back later, or delete it. Then start the game, load your game and save it. Your game money, missions and inventory do not change.

### The game crashes with code 0xC0000409?

This one happens inside the graphics driver, probably when Windows runs short of memory: the game reserved about 33 GB on our test PC. Close your browser, update your graphics driver, lower the textures, and give Windows a larger page file. If it goes on, pause the bundle to compare, then [tell us](../../issues/new).

### Translate the mod

Bundle Vice Launcher, **Translate**: write the name of your language, fill in the file with Notepad, check it, send it. Without the launcher, use the `TRANSLATE - TRADUCTION` folder. Unfinished files are welcome, and you will be credited.

### Found a bug?

Bundle Vice Launcher, **Troubleshoot** first, then **Report a bug**: it adds the technical details for you, without your Windows name. Without the launcher, run `BUG - RAPPORT - REPORT.bat` and attach `rapport-bug.txt` to a new [issue](../../issues).

---

## 🇫🇷 Français

### Les applis

| Appli | Ce que tu peux faire |
| --- | --- |
| **Vice Empire** | Dealer, cuisiner dans tes labos, prendre les quartiers des gangs, remplir des contrats, vendre des armes, braquer des banques. Cinq niveaux, de dealer de rue à baron. |
| **Vice Imo** | Acheter, louer et vendre plus de 650 logements, garages et commerces. Les décorer ou en faire des planques. |
| **Vice Auto** | Acheter des voitures neuves, ou d'occasion avec des annonces qui changent chaque jour. |
| **Vice Garage** | Ranger, retrouver, réparer, peindre, assurer et te faire livrer tes véhicules. |
| **Casino & Activity** | Machine à sous, blackjack, roulette, courses, paris sportifs, de vraies parties de golf, et des combats clandestins dans trois lieux. |
| **Vice Jobs** (nouveau) | Taxi, livraison, convoyage et lignes de bus, avec de vrais arrêts, des pourboires et des niveaux. |
| **Vice Bourse** (nouveau) | Actions, cryptos, et ta propre monnaie à lancer. |

Les sept applis partagent le même argent. Le mod s'efface pendant les missions de l'histoire.

### Ce qu'il te faut

- GTA VI, version **1.0.2.1**, joué hors ligne avec **VODKA**, **LARP** (Larp More Better) ou **Coroq**. **Tequila** est aussi pris en charge, mais pas encore testé en jeu.
- Windows. VISE et Kerosene sont inclus, tu n'as pas à les installer toi-même.

### Installation

1. Télécharge `Bundle-Vice.zip` dans la [dernière version](../../releases/latest).
2. Extrais **tout** le zip dans un dossier, puis ferme le jeu et son lanceur.
3. Ouvre `Bundle Vice Launcher.exe`, clique sur **Installer**, choisis ton lanceur de jeu et ta langue (français, anglais, espagnol ou portugais du Brésil).
4. Lance le jeu et sors ton téléphone. Les applis sont après celles du jeu, sur les pages 1 et 2 : descends jusqu'à la dernière ligne, puis encore une fois.

> Le launcher n'est pas signé : Windows peut afficher un avertissement « éditeur inconnu ». Si tu préfères ne pas l'utiliser, `INSTALLER - INSTALL.bat` fait la même installation.

### Mise à jour

Ouvre `Bundle Vice Launcher.exe` et clique sur **Installer ou réparer**. Tu viens de la 1.0 ou de la 1.1 ? Extrais le nouveau zip dans un nouveau dossier et installe, sans retirer l'ancienne version. Ta progression est gardée.

### Changer de lanceur de jeu

Vice Empire garde sa progression pour chaque lanceur du jeu. Installe sur le nouveau, puis ouvre **Réglages** dans Bundle Vice Launcher pour la reprendre.

### Mettre en pause ou désinstaller

Bundle Vice Launcher, **Réglages** : *Mettre le bundle en pause* ou *Retirer le bundle*. Ta progression est gardée.

### Recommencer à zéro

Bundle Vice Launcher, **Réglages**, *Ta sauvegarde du mod* : mets-la de côté pour la reprendre plus tard, ou supprime-la. Lance ensuite le jeu, charge ta partie et sauvegarde-la. Ton argent, tes missions et ton inventaire dans le jeu ne changent pas.

### Le jeu plante avec le code 0xC0000409 ?

Ce crash arrive dans le pilote de la carte graphique, sans doute quand Windows manque de mémoire : le jeu en réservait environ 33 Go sur notre PC de test. Ferme ton navigateur, mets à jour ton pilote graphique, baisse les textures, et donne plus de mémoire virtuelle à Windows. Si ça continue, mets le bundle en pause pour comparer, puis [dis-le-nous](../../issues/new).

### Traduire le mod

Bundle Vice Launcher, **Traduire** : écris le nom de ta langue, remplis le fichier avec le Bloc-notes, vérifie-le, envoie-le. Sans le launcher, prends le dossier `TRANSLATE - TRADUCTION`. Même incomplet, ton fichier est utile, et tu seras crédité.

### Un bug ?

Bundle Vice Launcher, **Dépannage** d'abord, puis **Signaler un bug** : il ajoute les informations techniques pour toi, sans ton nom Windows. Sans le launcher, lance `BUG - RAPPORT - REPORT.bat` et joins `rapport-bug.txt` à une nouvelle [issue](../../issues).

---

## Credits / Crédits

Developed by **Vito98** and **Claude** (Anthropic), the project's two main developers.
Développé par **Vito98** et **Claude** (Anthropic), les deux principaux développeurs du projet.

A huge thank you to the authors of the mods that inspired this bundle, or whose features it reuses.
Un grand merci aux auteurs des mods dont le bundle s'inspire, ou dont il réutilise des fonctionnalités :

letilav0 (VISE) · ACDevkit (Kerosene) · Ethan Aldrich (ViceHook) · Sylvester (VICEHUSTLING) · Yasuyoshi (Vice Imo) · pictoe (Vice Living) · THUOT (Vente d'arme) · SIEMIPIER (Bank Heist Mod) · ADR821 (VC Network) · Leering (PandaMart) · AvixWinner (Open All Interiors) · GusM (AUTOVice) · Vadim Pavliukevich (Tee Time) · eyedeuh (Fight Club VI, with permission / avec son accord) · DurtyFree (GTA VI Data Dumps) · dazacode (phone-kit) · bagelshootingvertigo (vise-trailer) · Piixell (Palmshift) · gtadb.org · rage.tools · fbritoferreira (Open GTA 6 Map)

Full list: `CREDITS.txt`, in the download. / Liste complète : `CREDITS.txt`, dans le téléchargement.

## License / Licence

The bundle is free, and you can modify it. It brings together work under several licenses (MIT, GPL 3.0, CC BY 4.0, CC BY-NC 4.0, OFL): each part keeps its own, listed in `CREDITS.txt` and in the `licences` folder. **Selling it is not allowed.**

Le bundle est gratuit et modifiable. Il réunit des travaux sous plusieurs licences (MIT, GPL 3.0, CC BY 4.0, CC BY-NC 4.0, OFL) : chaque partie garde la sienne, indiquée dans `CREDITS.txt` et dans le dossier `licences`. **Il est interdit de le vendre.**

GTA VI belongs to Rockstar Games and Take-Two Interactive. This project is not affiliated with them.
GTA VI appartient à Rockstar Games et Take-Two Interactive. Ce projet n'a aucun lien avec eux.
