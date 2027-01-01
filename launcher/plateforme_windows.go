package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

const sansFenetre = 0x08000000

func cacher(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: sansFenetre}
}
func powershell() string {
	p := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if existe(p) {
		return p
	}
	return "powershell.exe"
}
func ouvrir(p string) {
	v, _ := windows.UTF16PtrFromString("open")
	f, _ := windows.UTF16PtrFromString(p)
	windows.ShellExecute(0, v, f, nil, nil, windows.SW_SHOWNORMAL)
}
func lancerExe(p string) error {
	v, _ := windows.UTF16PtrFromString("open")
	f, _ := windows.UTF16PtrFromString(p)
	d, _ := windows.UTF16PtrFromString(filepath.Dir(p))
	return windows.ShellExecute(0, v, f, nil, d, windows.SW_SHOWNORMAL)
}
func montrer(f string) {
	c := exec.Command("explorer.exe")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + f + `"`}
	c.Start()
}
func blocNotes(f string) { exec.Command("notepad.exe", f).Start() }

// Bureau, Documents : là où Windows les a vraiment mis (OneDrive compris).
func dossiersPerso() []string {
	var r []string
	for _, k := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Desktop, windows.FOLDERID_Documents, windows.FOLDERID_Downloads} {
		if p, e := windows.KnownFolderPath(k, 0); e == nil {
			r = append(r, p)
		}
	}
	return r
}
func disques() []string {
	var r []string
	m, _ := windows.GetLogicalDrives()
	for i := 0; i < 26; i++ {
		if m&(1<<i) != 0 {
			d := string(rune('A'+i)) + `:\`
			p, _ := windows.UTF16PtrFromString(d)
			if windows.GetDriveType(p) == windows.DRIVE_FIXED {
				r = append(r, d)
			}
		}
	}
	return r
}
func langueWindows(connues ...string) string {
	l, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	for _, x := range l {
		for _, g := range connues {
			if strings.HasPrefix(strings.ToLower(x), g) {
				return g
			}
		}
	}
	return "en"
}
func versionWindows() string {
	v := windows.RtlGetVersion()
	n := "10"
	if v.BuildNumber >= 22000 {
		n = "11"
	}
	return fmt.Sprintf("Windows %s (%d)", n, v.BuildNumber)
}

// Le jeu ou son lanceur tourne-t-il ?
func jeuOuvert() bool {
	s, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(s)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	nom := map[string]string{"VODKA": "vodka", "Tequila": "tequila", "Coroq": "coroq", "Darner": "darner", "Suspect": "suspect", "Mandy": "leonida"}[nomJeu(regl.Jeu)]
	if nom == "" {
		nom = "larp"
	}
	for e = windows.Process32First(s, &p); e == nil; e = windows.Process32Next(s, &p) {
		if strings.HasPrefix(strings.ToLower(windows.UTF16ToString(p.ExeFile[:])), nom) {
			return true
		}
	}
	return false
}
func choisirDossier(titre string) string {
	c := exec.Command(powershell(), "-NoProfile", "-STA", "-Command", `[Console]::OutputEncoding=New-Object Text.UTF8Encoding($false); Add-Type -AssemblyName System.Windows.Forms; $f=New-Object Windows.Forms.Form -Property @{TopMost=$true;ShowInTaskbar=$false;Opacity=0}; $f.Show(); $d=New-Object Windows.Forms.FolderBrowserDialog; $d.Description=$env:VB_TITRE; if($d.ShowDialog($f) -eq 'OK'){$d.SelectedPath}; $f.Close()`)
	c.Env = append(os.Environ(), "VB_TITRE="+titre)
	cacher(c)
	b, _ := c.Output()
	return strings.TrimSpace(string(b))
}
func boite(texte string, question bool) bool {
	t, _ := windows.UTF16PtrFromString(texte)
	n, _ := windows.UTF16PtrFromString("Bundle Vice")
	g := uint32(windows.MB_ICONINFORMATION)
	if question {
		g |= windows.MB_YESNO
	}
	r, _ := windows.MessageBox(0, t, n, g)
	return r == 6
}

// Une deuxième ouverture ramène la première fenêtre au lieu d'en ouvrir une autre.
func seul() bool {
	n, _ := windows.UTF16PtrFromString("BundleViceLauncher")
	_, e := windows.CreateMutex(nil, false, n)
	if e != windows.ERROR_ALREADY_EXISTS {
		return true
	}
	u := windows.NewLazySystemDLL("user32.dll")
	t, _ := windows.UTF16PtrFromString(Titre)
	if h, _, _ := u.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(t))); h != 0 {
		u.NewProc("ShowWindow").Call(h, 9)
		u.NewProc("SetForegroundWindow").Call(h)
	}
	return false
}

// La petite DLL officielle de Microsoft qui ouvre WebView2 : posée puis chargée normalement, par son chemin complet.
// (Chargée depuis la mémoire, comme le ferait la bibliothèque sans cela, elle inquiéterait les antivirus.)
func poserWebview() {
	f := filepath.Join(donnees(), "WebView2Loader.dll")
	if b, e := os.ReadFile(f); e != nil || !bytes.Equal(b, webviewloader.WebView2Loader) {
		os.WriteFile(f, webviewloader.WebView2Loader, 0o644)
	}
	windows.LoadDLL(f)
}

// Barre de titre crème et texte prune, ou l'inverse la nuit (Windows 11). Windows 10 ignore ces deux réglages (35 et 36).
var poignee uintptr

func barreTitre(sombre bool) {
	if poignee == 0 {
		return
	}
	fond, texte := uint32(0x00D9EAF7), uint32(0x002A1D2F)
	if sombre {
		fond, texte = 0x0022131B, 0x00DBEAF8
	}
	dwm := windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	for _, x := range [][2]uint32{{35, fond}, {36, texte}} {
		c := x[1]
		dwm.Call(poignee, uintptr(x[0]), uintptr(unsafe.Pointer(&c)), 4)
	}
}

func fenetre(adresse string) {
	if regl.Sombre { // la couleur de la page avant qu'elle ne se charge
		os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "0xFF1B1322")
	} else {
		os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "0xFFF7EAD9")
	}
	poserWebview()
	if v, e := webviewloader.GetInstalledVersion(); e != nil || v == "" {
		if boite(tr("sansWebview"), true) {
			ouvrir("https://go.microsoft.com/fwlink/p/?LinkId=2124703")
		}
		return
	}
	// La taille suit le réglage d'échelle de Windows (125 %, 150 %...), sans dépasser l'écran.
	u := windows.NewLazySystemDLL("user32.dll")
	k := 1.0
	if p := u.NewProc("GetDpiForSystem"); p.Find() == nil {
		if d, _, _ := p.Call(); d > 0 {
			k = float64(d) / 96
		}
	}
	ex, _, _ := u.NewProc("GetSystemMetrics").Call(0)
	ey, _, _ := u.NewProc("GetSystemMetrics").Call(1)
	l, m := min(int(1200*k), int(ex)*95/100), min(int(800*k), int(ey)*88/100)
	w := webview2.NewWithOptions(webview2.WebViewOptions{DataPath: filepath.Join(donnees(), "Affichage"), AutoFocus: true,
		WindowOptions: webview2.WindowOptions{Title: Titre, Width: uint(l), Height: uint(m), IconId: 1, Center: true}})
	if w == nil {
		boite(tr("sansWebview"), false)
		return
	}
	defer w.Destroy()
	poignee = uintptr(w.Window())
	barreTitre(regl.Sombre)
	w.SetSize(min(int(980*k), l), min(int(640*k), m), webview2.HintMin)
	w.Navigate(adresse)
	w.Run()
}


// Vers la corbeille de Windows, jamais effacé pour de bon. Les chemins passent par une variable, pas par la commande.
func corbeille(l []string) error {
	c := exec.Command(powershell(), "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command",
		`Add-Type -AssemblyName Microsoft.VisualBasic; foreach ($f in ($env:VB_CORBEILLE -split "`+"`"+`n")) { if ($f -and (Test-Path -LiteralPath $f -PathType Leaf)) { [Microsoft.VisualBasic.FileIO.FileSystem]::DeleteFile($f, 'OnlyErrorDialogs', 'SendToRecycleBin') } }; if (($env:VB_CORBEILLE -split "`+"`"+`n") | Where-Object { $_ -and (Test-Path -LiteralPath $_) }) { exit 1 }`)
	c.Env = append(os.Environ(), "VB_CORBEILLE="+strings.Join(l, "\n"))
	cacher(c)
	if e := c.Run(); e != nil {
		return errors.New(tr("bonusCorbeille"))
	}
	return nil
}
