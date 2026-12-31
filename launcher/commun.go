// Launcher du Bundle Vice (licence MIT) : installe, met à jour, répare et explique le mod.
// Le travail d'installation est fait par « INSTALLER - INSTALL.bat », le même que sans launcher.
package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const (
	Depot    = "V-de-Vito/Vice-Bundle"
	Bat      = "INSTALLER - INSTALL.bat"
	Fiche    = "bundle-vice-fichiers.txt"
	NomDonne = "Bundle Vice Launcher"
)

// GitHub peut être remplacé pendant les essais.
func github() string {
	if v := os.Getenv("VB_GITHUB"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "https://github.com"
}

func existe(p string) bool { _, e := os.Stat(p); return e == nil }
func estDossier(p string) bool {
	i, e := os.Stat(p)
	return e == nil && i.IsDir()
}
func lire(p string) string { b, _ := os.ReadFile(p); return strings.TrimPrefix(string(b), "\ufeff") }

// Un chemin écrit avec des « \ », comme dans la fiche du bundle.
func sous(d, n string) string { return filepath.Join(d, filepath.FromSlash(strings.ReplaceAll(n, `\`, "/"))) }

func copier(de, vers string) error {
	if e := os.MkdirAll(filepath.Dir(vers), 0o755); e != nil {
		return e
	}
	a, e := os.Open(de)
	if e != nil {
		return e
	}
	defer a.Close()
	b, e := os.Create(vers)
	if e != nil {
		return e
	}
	if _, e = io.Copy(b, a); e != nil {
		b.Close()
		return e
	}
	return b.Close()
}

// ------------------------------------------------------------------ les réglages du launcher

type Rapport struct {
	Numero int    `json:"numero"`
	Titre  string `json:"titre"`
	Date   string `json:"date"`
	Etat   string `json:"etat"`
	Url    string `json:"url"`
}
type Reglages struct {
	Langue    string    `json:"langue"`    // celle du launcher
	LangueMod string    `json:"langueMod"` // celle du mod
	Jeu       string    `json:"jeu"`       // le dossier choisi
	Dossiers  []string  `json:"dossiers"`  // ceux que le joueur a montrés
	Auto      bool      `json:"auto"`
	Copie     bool      `json:"copie"`
	Kerosene  bool      `json:"kerosene"`
	Photos    bool      `json:"photos"`
	Sombre    bool      `json:"sombre"`
	Rapports  []Rapport `json:"rapports"`
}

var (
	verrou sync.Mutex
	regl   = Reglages{Auto: true, Copie: true, Kerosene: true, Photos: true}
)

func donnees() string {
	b := os.Getenv("LOCALAPPDATA")
	if b == "" {
		b, _ = os.UserCacheDir()
	}
	d := filepath.Join(b, NomDonne)
	os.MkdirAll(d, 0o755)
	return d
}
func chargerReglages() {
	json.Unmarshal([]byte(lire(filepath.Join(donnees(), "reglages.json"))), &regl)
	if regl.Langue == "" {
		regl.Langue = langueWindows("fr", "es", "pt", "en", "tr", "ru", "zh")
	}
	if regl.LangueMod == "" {
		regl.LangueMod = langueWindows("fr", "es", "pt", "en", "tr", "ru", "zh")
	}
}
func garderReglages() {
	b, _ := json.MarshalIndent(regl, "", " ")
	f := filepath.Join(donnees(), "reglages.json")
	if os.WriteFile(f+".neuf", b, 0o644) == nil {
		os.Rename(f+".neuf", f)
	}
}

// ------------------------------------------------------------------ le dossier du bundle

func complet(d string) bool {
	return existe(filepath.Join(d, Bat)) && existe(filepath.Join(d, "fichiers", "scripts", "vice_core.luau")) &&
		existe(filepath.Join(d, "outils", "VISE", "vise_core.dll")) && existe(filepath.Join(d, "langues", "en", "scripts", "vice_core.luau"))
}
func dossierExe() string {
	if v := os.Getenv("VB_ICI"); v != "" {
		return v
	}
	e, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(e)
}

// À côté du launcher, ou dans son propre dossier s'il a été téléchargé seul.
func dossierBundle() string {
	x := dossierExe()
	for _, d := range []string{x, filepath.Join(x, "Bundle Vice")} {
		if complet(d) || existe(filepath.Join(d, "contenu.dat")) {
			return d
		}
	}
	return filepath.Join(donnees(), "Bundle Vice")
}

var reVersion = regexp.MustCompile(`\d+\.\d+(\.\d+)?`)

func versionDe(d string) string { return reVersion.FindString(lire(filepath.Join(d, "version.txt"))) }

// a est-elle plus récente que b ?
func plusRecente(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		p, q := 0, 0
		if i < len(x) {
			p = nombre(x[i])
		}
		if i < len(y) {
			q = nombre(y[i])
		}
		if p != q {
			return p > q
		}
	}
	return false
}
func nombre(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
