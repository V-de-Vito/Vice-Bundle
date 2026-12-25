# Bundle Vice Launcher

Source code of the launcher (Go, with the WebView2 window of Windows). It runs the bundle's own `INSTALLER - INSTALL.bat` script and shows its progress.
Code source du launcher (Go, avec la fenêtre WebView2 de Windows). Il lance le script `INSTALLER - INSTALL.bat` du bundle et montre où il en est.

Build / Fabriquer : `fabriquer.sh`. The libraries go in `../godeps` / Les bibliothèques vont dans `../godeps` : `jchv/go-webview2`, `jchv/go-winloader`, `golang/sys`, `tc-hib/winres`.
