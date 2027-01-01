package main

// Où sont VODKA, Tequila, LARP, Darner, Coroq, Mandy et Suspect ? Les mêmes règles que l'installateur.

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Jeu struct {
	Nom      string `json:"nom"`
	Dossier  string `json:"dossier"`
	Court    string `json:"court"`
	Installe bool   `json:"installe"`
	Pause    bool   `json:"pause"`
	Version  string `json:"version"`
	Langue   string `json:"langue"`
	Vise     string `json:"vise"`
	Progres  string `json:"progres"`
	Sorte    string `json:"sorte"` // la phrase qui l'explique : lx_<sorte>
}

var (
	reMoteur = regexp.MustCompile(`(?i)^(vodka|tequila|larp|leonida).*\.exe$`)
	rePas    = regexp.MustCompile(`(?i)launcher|setup|install|updat|mods|modman|fixer`)
	reNoms   = regexp.MustCompile(`(?i)vodka|tequila|larp|lmb|darner|mandy|suspect|leonida`)
)

func moteurs(d string) []string {
	var r []string
	l, _ := os.ReadDir(d)
	for _, f := range l {
		if !f.IsDir() && reMoteur.MatchString(f.Name()) && !rePas.MatchString(f.Name()) {
			r = append(r, f.Name())
		}
	}
	return r
}
func coroqReglages() string {
	if a := os.Getenv("APPDATA"); a != "" {
		return filepath.Join(a, "Coroq", "settings")
	}
	return ""
}
func dossierCoroq() string {
	r, l := coroqReglages(), os.Getenv("LOCALAPPDATA")
	i, e := os.Stat(r)
	if r == "" || l == "" || e != nil || i.IsDir() {
		return ""
	}
	return filepath.Join(l, "Coroq", "bundle-vice")
}

// Larp More Better 0.9 et suivants : larp.exe est à la racine, à côté du launcher ; les mods aussi, plus dans « bin ».
// Tant que « Prepare to Play » ne l'a pas fabriqué, ce dossier ne compte pas (même s'il reste un vieux « bin »).
func lmbNatif(d string) (natif, pasPret bool) {
	moteur, launcher, outils := existe(filepath.Join(d, "larp.exe")), existe(filepath.Join(d, "larp-launcher.exe")), existe(filepath.Join(d, "tools", "larp_runtime.dll"))
	return moteur && (launcher || outils || existe(filepath.Join(d, "larp_runtime.dll"))), !moteur && launcher && outils
}

// Darner : darner.exe fabrique le vrai jeu dans « native ». VISE et les mods vont là-dedans.
func darnerNatif(d string) (natif string, darner bool) {
	h := d
	if strings.EqualFold(filepath.Base(d), "native") {
		h = filepath.Dir(d)
	}
	if !existe(filepath.Join(h, "darner.exe")) {
		return "", false
	}
	n := filepath.Join(h, "native")
	if existe(filepath.Join(n, "darner.exe")) && existe(filepath.Join(n, "darner_native.dll")) {
		return n, true
	}
	return "", true
}

// Suspect Native (Suspect, ex VICtory Suspect) : un Darner modifié. suspect-native.exe fabrique le jeu dans « native »
// (%LOCALAPPDATA%\Suspect\native\native). Rend ce dossier, « » s'il n'est pas encore fabriqué ; suspect : faux si ce n'est pas lui.
func suspectNatif(d string) (natif string, suspect bool) {
	for _, h := range []string{d, filepath.Dir(d), filepath.Join(d, "native")} {
		if !existe(filepath.Join(h, "suspect-native.exe")) {
			continue
		}
		if strings.EqualFold(filepath.Base(h), "native") && existe(filepath.Join(h, "suspect_native.dll")) {
			continue // c'est déjà le jeu
		}
		n := filepath.Join(h, "native")
		if existe(filepath.Join(n, "suspect-native.exe")) && (existe(filepath.Join(n, "suspect_native.dll")) || existe(filepath.Join(n, "darner_native.dll"))) {
			return n, true
		}
		return "", true
	}
	return "", false
}

// Mandy : son lanceur retient où est leonida.exe. VISE va à côté.
func dossierMandy() string {
	a := os.Getenv("APPDATA")
	if a == "" {
		return ""
	}
	var c struct {
		Paths struct {
			LeonidaExe string `json:"leonidaExe"`
		} `json:"paths"`
		InstallDir string `json:"installDir"`
	}
	if json.Unmarshal([]byte(lire(filepath.Join(a, "app.mandy.launcher", "launcher-config.json"))), &c) != nil {
		return ""
	}
	if c.Paths.LeonidaExe != "" {
		return c.Paths.LeonidaExe
	}
	return c.InstallDir
}

// Darner écrit dans ses journaux où il a mis le jeu : n'importe quel nom, n'importe quel disque.
var reDarner = regexp.MustCompile(`(?m)^native\s+(?:wrote [^\r\n]* to )?(\S[^\r\n]*?[\\/]native)(?:[\\/]darner\.exe)?[ \t]*\r?$`)

func journauxDarner() []string {
	b := os.Getenv("LOCALAPPDATA")
	if b == "" {
		return nil
	}
	l, _ := filepath.Glob(filepath.Join(b, "darner", "logs", "darner-play-*.log"))
	sort.Sort(sort.Reverse(sort.StringSlice(l))) // la date est dans le nom
	var r []string
	vus := 0
	for _, f := range l {
		if n := filepath.Base(f); strings.Contains(n, "native") || strings.Contains(n, "pipelines") || vus >= 5 {
			continue
		}
		vus++
		h, e := os.Open(f)
		if e != nil {
			continue
		}
		t := make([]byte, 8192)
		n, _ := io.ReadFull(h, t)
		h.Close()
		for _, m := range reDarner.FindAllStringSubmatch(string(t[:n]), -1) {
			r = append(r, strings.ReplaceAll(m[1], "<user>", os.Getenv("USERNAME")))
		}
	}
	return r
}
func dossierJeu(p string) string {
	p = strings.TrimRight(strings.TrimSpace(p), `\/`)
	if p == "" {
		return ""
	}
	c := dossierCoroq()
	if c != "" && strings.EqualFold(p, c) {
		return c
	}
	i, e := os.Stat(p)
	if e != nil {
		return ""
	}
	fichier := ""
	if !i.IsDir() {
		fichier, p = strings.ToLower(filepath.Base(p)), filepath.Dir(p)
	}
	if n, s := suspectNatif(p); s {
		return n
	}
	// « native » de Mandy et de Tequila : le même lanceur, un cran au-dessus (VISE y sert les deux moteurs de Mandy)
	if _, d := darnerNatif(p); !d && strings.EqualFold(filepath.Base(p), "native") && len(moteurs(filepath.Dir(p))) > 0 {
		p = filepath.Dir(p)
	}
	// (un autre lanceur dans le même dossier que Darner : c'est lui, sauf si on désigne darner.exe ou native)
	if n, d := darnerNatif(p); d {
		autre, _ := lmbNatif(p)
		if strings.HasPrefix(fichier, "darner") || strings.EqualFold(filepath.Base(p), "native") || !autre && len(moteurs(p)) == 0 {
			return n
		}
	}
	if c != "" {
		for _, n := range []string{"Coroq.exe", "coroq-engine.exe"} {
			if existe(filepath.Join(p, n)) {
				return c
			}
		}
	}
	if b := strings.ToLower(filepath.Base(p)); b == "bin" || b == "tools" {
		if n, a := lmbNatif(filepath.Dir(p)); n || a {
			p = filepath.Dir(p)
		}
	}
	if n, a := lmbNatif(p); n {
		return p
	} else if a {
		return ""
	}
	for _, d := range []string{p, filepath.Join(p, "bin"), filepath.Join(p, "runner"), filepath.Join(p, "runner", "bin")} {
		if estDossier(d) && len(moteurs(d)) > 0 {
			return d
		}
	}
	return ""
}
func nomJeu(d string) string {
	if c := dossierCoroq(); c != "" && strings.EqualFold(d, c) {
		return "Coroq"
	}
	if n, _ := suspectNatif(d); n != "" && strings.EqualFold(filepath.Base(d), "native") {
		return "Suspect"
	}
	if n, _ := darnerNatif(d); n != "" && strings.EqualFold(filepath.Base(d), "native") {
		return "Darner"
	}
	if n, _ := lmbNatif(d); n {
		return "Larp More Better"
	}
	m := strings.ToLower(strings.Join(moteurs(d), " "))
	switch {
	case strings.Contains(m, "vodka"):
		return "VODKA"
	case strings.Contains(m, "tequila"):
		return "Tequila"
	case strings.Contains(m, "leonida"):
		return "Mandy"
	case existe(filepath.Join(filepath.Dir(d), "larp-launcher.exe")):
		return "Larp More Better"
	}
	return "LARP"
}
func sousDossiers(d string) []string {
	var r []string
	l, _ := os.ReadDir(d)
	for _, f := range l {
		if f.IsDir() && len(r) < 300 {
			r = append(r, filepath.Join(d, f.Name()))
		}
	}
	return r
}
func chercherJeux() []Jeu {
	var pistes []string
	aj := func(p ...string) { pistes = append(pistes, p...) }
	aj(regl.Jeu)
	aj(regl.Dossiers...)
	aj(dossierCoroq())
	aj(journauxDarner()...)
	aj(dossierMandy())
	if l := os.Getenv("LOCALAPPDATA"); l != "" {
		aj(filepath.Join(l, "Suspect", "native"))
	}
	if a := os.Getenv("APPDATA"); a != "" {
		for _, n := range []string{"app.skuza.vodka", "app.tequila.launcher"} {
			var c struct {
				Paths struct {
					LarpExe string `json:"larpExe"`
				} `json:"paths"`
			}
			if json.Unmarshal([]byte(lire(filepath.Join(a, n, "launcher-config.json"))), &c) == nil {
				aj(c.Paths.LarpExe)
			}
		}
	}
	maison, _ := os.UserHomeDir()
	ici := dossierExe()
	pres := []string{filepath.Dir(ici), filepath.Dir(filepath.Dir(ici)), maison}
	pres = append(pres, dossiersPerso()...)
	if maison != "" {
		pres = append(pres, filepath.Join(maison, "Desktop"), filepath.Join(maison, "Documents"), filepath.Join(maison, "Downloads"))
	}
	for _, b := range pres {
		aj(b)
		for _, f := range sousDossiers(b) {
			aj(f)
			if reNoms.MatchString(filepath.Base(f)) {
				aj(sousDossiers(f)...)
			}
		}
	}
	var loin []string
	if l := os.Getenv("LOCALAPPDATA"); l != "" {
		loin = append(loin, l, filepath.Join(l, "Programs"))
	}
	for _, q := range disques() {
		loin = append(loin, q)
		for _, n := range []string{"Games", "Jeux", "GTA", "GTA VI", "GTA 6"} {
			loin = append(loin, filepath.Join(q, n))
		}
	}
	for _, b := range loin {
		for _, f := range sousDossiers(b) {
			if reNoms.MatchString(filepath.Base(f)) {
				aj(f)
				aj(sousDossiers(f)...)
			}
		}
	}
	vus := map[string]bool{}
	r := []Jeu{}
	var toutes []string
	for _, p := range pistes {
		toutes = append(toutes, p)
		if p != "" && !strings.EqualFold(filepath.Base(p), "native") {
			if n, _ := darnerNatif(p); n != "" {
				toutes = append(toutes, n)
			}
			if n, _ := suspectNatif(p); n != "" {
				toutes = append(toutes, n)
			}
		}
	}
	for _, p := range toutes {
		d := dossierJeu(p)
		if d == "" || vus[strings.ToLower(d)] {
			continue
		}
		vus[strings.ToLower(d)] = true
		r = append(r, decrire(d))
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].Installe && !r[j].Installe })
	return r
}
func decrire(d string) Jeu {
	j := Jeu{Nom: nomJeu(d), Dossier: d, Court: d, Vise: versionVise(d), Progres: progres(d)}
	if m, _ := os.UserHomeDir(); m != "" && strings.HasPrefix(strings.ToLower(d), strings.ToLower(m)) {
		j.Court = "…" + d[len(m):]
	}
	j.Sorte = sorteJeu(d, j.Nom)
	j.Pause = existe(filepath.Join(d, dossierPause))
	j.Installe = existe(filepath.Join(d, Fiche)) || j.Pause
	if j.Installe {
		if m := strings.Fields(lire(filepath.Join(d, fichierMarque))); len(m) == 2 { // écrit par l'installateur : « 2.0.0 fr »
			j.Version, j.Langue = m[0], m[1]
		}
	}
	return j
}

func sorteJeu(d, nom string) string {
	switch nom {
	case "VODKA":
		if strings.Contains(strings.ToLower(strings.Join(moteurs(d), " ")), "continued") {
			return "vodkac"
		}
		return "vodka"
	case "Larp More Better":
		return "lmb"
	}
	return strings.ToLower(nom)
}

var reVise = regexp.MustCompile(`"version"\s*:\s*"(\d+\.\d+\.\d+)`)

func versionVise(d string) string {
	if !existe(filepath.Join(d, "vise_core.dll")) {
		return ""
	}
	if m := reVise.FindStringSubmatch(lire(filepath.Join(d, "vise-bundle.json"))); m != nil {
		return m[1]
	}
	return ""
}

// ------------------------------------------------------------------ jouer

func exeLanceur(d string) string {
	var pistes []string
	if nomJeu(d) == "Coroq" {
		l := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Coroq")
		pistes = []string{filepath.Join(l, "Coroq.exe"), filepath.Join(l, "coroq-desktop.exe")}
		for _, p := range regl.Dossiers {
			pistes = append(pistes, filepath.Join(p, "Coroq.exe"))
		}
	} else if nomJeu(d) == "Darner" {
		pistes = []string{filepath.Join(filepath.Dir(d), "darner.exe")}
	} else if nomJeu(d) == "Suspect" {
		pistes = []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Suspect", "Suspect-Launcher.exe"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Suspect", "VICtory-Suspect-Launcher.exe")}
	} else if nomJeu(d) == "Mandy" {
		pistes = []string{filepath.Join(d, "Mandy.exe"), filepath.Join(d, "mandy.exe")}
	} else {
		for _, x := range []string{d, filepath.Dir(d), filepath.Dir(filepath.Dir(d))} {
			l, _ := os.ReadDir(x)
			for _, f := range l {
				n := strings.ToLower(f.Name())
				if strings.HasSuffix(n, ".exe") && strings.Contains(n, "launcher") && reNoms.MatchString(n) {
					pistes = append(pistes, filepath.Join(x, f.Name()))
				}
			}
		}
		for _, m := range moteurs(d) {
			pistes = append(pistes, filepath.Join(d, m))
		}
	}
	for _, p := range pistes {
		if existe(p) {
			return p
		}
	}
	return ""
}
