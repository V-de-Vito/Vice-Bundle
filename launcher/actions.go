package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	dossierPause  = "bundle-vice-en-pause"
	fichierMarque = "bundle-vice-version.txt"
)

var reSimple = regexp.MustCompile(`^(scripts|plugins|mods)\\`)

// Les fichiers que le bundle a posés dans le jeu.
func fiche(jeu string) []string {
	var r []string
	for _, l := range strings.Split(strings.ReplaceAll(lire(filepath.Join(jeu, Fiche)), "\r", ""), "\n") {
		if reSimple.MatchString(l) && !strings.Contains(l, "..") && !strings.Contains(l, ":") {
			r = append(r, l)
		}
	}
	return r
}

// ------------------------------------------------------------------ installer, réparer, mettre à jour

func faireInstallation(t *Tache, jeu string) int {
	if jeuOuvert() {
		t.dire(tr("jeuOuvert"))
		return 3
	}
	if existe(filepath.Join(jeu, dossierPause)) {
		if e := reprendre(jeu); e != nil {
			t.dire(e.Error())
			return 5
		}
	}
	ici := dossierBundle()
	if existe(filepath.Join(ici, "contenu.dat")) {
		if e := preparerEssai(t, ici); e != nil {
			t.dire(e.Error())
			return 2
		}
	}
	if !complet(ici) { // launcher téléchargé seul : il va chercher le bundle
		tag, num := derniereVersion()
		if tag == "" {
			t.dire(tr("sansInternet"))
			return 6
		}
		t.avance(1, 2)
		t.dire(tr("telecharge") + " " + num)
		if e := telecharger(t, tag, ici, 2, 28); e != nil {
			t.dire(e.Error())
			return 6
		}
	}
	if regl.Copie {
		sauvegarder(jeu)
	}
	plus := []string{}
	if !regl.Auto {
		plus = append(plus, "VB_MAJ=1")
	}
	c := installateur(t, ici, jeu, "1", plus...)
	if c == 0 {
		amenerProgression(t, jeu)
	}
	return c
}
func faireRetrait(t *Tache, jeu string) int {
	if jeuOuvert() {
		t.dire(tr("jeuOuvert"))
		return 3
	}
	if existe(filepath.Join(jeu, dossierPause)) {
		if e := reprendre(jeu); e != nil {
			t.dire(e.Error())
			return 5
		}
	}
	return installateur(t, dossierBundle(), jeu, "2")
}

// Une version d'avant : téléchargée à part, puis posée par son propre installateur.
func faireRetour(t *Tache, jeu string) int {
	if jeuOuvert() {
		t.dire(tr("jeuOuvert"))
		return 3
	}
	tag, num := versionAvant(versionInstallee(jeu))
	if tag == "" {
		t.dire(tr("rienAvant"))
		return 6
	}
	d := filepath.Join(donnees(), "Versions", num)
	if !complet(d) {
		os.MkdirAll(filepath.Dir(d), 0o755)
		t.dire(tr("telecharge") + " " + num)
		if e := telecharger(t, tag, d, 2, 28); e != nil {
			t.dire(e.Error())
			return 6
		}
	}
	regl.Auto = false // sinon la prochaine réparation remettrait la dernière version
	garderReglages()
	return installateur(t, d, jeu, "1", "VB_MAJ=1")
}
func versionInstallee(jeu string) string {
	if v := decrire(jeu).Version; v != "" {
		return v
	}
	return versionDe(dossierBundle())
}

// Une copie des scripts posés, avant de les remplacer (les images ne changent presque jamais).
func sauvegarder(jeu string) {
	l := fiche(jeu)
	if len(l) == 0 {
		return
	}
	d := filepath.Join(donnees(), "Copie")
	os.RemoveAll(d)
	for _, n := range l {
		if e := strings.ToLower(filepath.Ext(n)); e != ".jpg" && e != ".png" {
			copier(sous(jeu, n), sous(d, n))
		}
	}
	copier(filepath.Join(jeu, Fiche), filepath.Join(d, Fiche))
}

// Dossier d'essai de Vito98 : « contenu.dat » complète le dossier, et la base vient de « ..\Bundle Vice ».
func preparerEssai(t *Tache, ici string) error {
	dat := filepath.Join(ici, "contenu.dat")
	i, e := os.Stat(dat)
	if e != nil {
		return nil
	}
	marque := filepath.Join(donnees(), "essai.txt")
	moi := dat + "|" + i.ModTime().UTC().String()
	if lire(marque) == moi && complet(ici) {
		return nil
	}
	t.dire(tr("prepare"))
	base := filepath.Join(filepath.Dir(ici), "Bundle Vice")
	filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "installation.log" {
			return nil
		}
		r, _ := filepath.Rel(base, p)
		if v := filepath.Join(ici, r); !existe(v) {
			copier(p, v)
		}
		return nil
	})
	b, e := os.ReadFile(dat)
	if e != nil {
		return e
	}
	b2, _ := os.ReadFile(filepath.Join(ici, "contenu2.dat")) // la suite, quand un seul fichier serait trop gros à livrer
	b = append(b, b2...)
	for k := 0; k+2 <= len(b); {
		n := int(binary.LittleEndian.Uint16(b[k:]))
		nom := string(b[k+2 : k+2+n])
		k += 2 + n
		l := int(binary.LittleEndian.Uint32(b[k:]))
		p := sous(ici, nom)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if e = os.WriteFile(p, b[k+4:k+4+l], 0o644); e != nil {
			return e
		}
		k += 4 + l
	}
	return os.WriteFile(marque, []byte(moi), 0o644)
}

// ------------------------------------------------------------------ mettre en pause, reprendre

func deplacer(de, vers string, noms []string) error {
	var faits []string
	for _, n := range noms {
		a, b := sous(de, n), sous(vers, n)
		if !existe(a) {
			continue
		}
		os.MkdirAll(filepath.Dir(b), 0o755)
		if e := os.Rename(a, b); e != nil { // rien à moitié : tout revient
			for _, f := range faits {
				os.Rename(sous(vers, f), sous(de, f))
			}
			return e
		}
		faits = append(faits, n)
	}
	return nil
}
func pauser(jeu string) error {
	l := append(fiche(jeu), Fiche)
	return deplacer(jeu, filepath.Join(jeu, dossierPause), l)
}
func reprendre(jeu string) error {
	p := filepath.Join(jeu, dossierPause)
	if e := deplacer(p, jeu, append(fiche(p), Fiche)); e != nil {
		return e
	}
	return os.RemoveAll(p)
}

// ------------------------------------------------------------------ les scripts de VISE

// Vu chez un joueur : VODKA Continued avait écrit un vise.ini avec « enable_luau_watch = false ». Tous les fichiers étaient là, et aucune appli en jeu.
var reCoupe = regexp.MustCompile(`(?mi)^([ \t]*enable_luau_watch[ \t]*=[ \t]*)(?:false|0)([ \t]*(?:[#;][^\r\n]*)?\r?)$`)

func luauAsi(jeu string) string { return filepath.Join(jeu, "plugins", "vise-luau.asi") }
func scriptsAllumes(jeu string) bool {
	return !reCoupe.MatchString(lire(filepath.Join(jeu, "vise.ini"))) && existe(luauAsi(jeu))
}

// Remet les scripts en marche ; le reste de vise.ini ne bouge pas.
func rallumerScripts(jeu string) {
	f := filepath.Join(jeu, "vise.ini")
	if b, e := os.ReadFile(f); e == nil && reCoupe.Match(b) {
		os.WriteFile(f, reCoupe.ReplaceAll(b, []byte("${1}true${2}")), 0o644)
	}
	if off := filepath.Join(jeu, "plugins", ".disabled", "vise-luau.asi"); !existe(luauAsi(jeu)) && existe(off) {
		os.Rename(off, luauAsi(jeu))
	}
}

// ------------------------------------------------------------------ vérifier

type Controle struct {
	Nom    string `json:"nom"` // une clé de texte
	Detail string `json:"detail"`
	N      string `json:"n"` // un nombre ou un nom à mettre dans le détail
	Bon    bool   `json:"bon"`
}

var reErreur = regexp.MustCompile(`(?i)^\[ERROR\].*(vice_|drug_|bhm|vente_armes)|problème, la boucle`)

func verifier(jeu string) []Controle {
	r := []Controle{}
	aj := func(nom string, bon bool, oui, non, n string) {
		d := non
		if bon {
			d = oui
		}
		r = append(r, Controle{nom, d, n, bon})
	}
	aj("cJeu", !jeuOuvert(), "cJeuOui", "cJeuNon", "")
	l := fiche(jeu)
	manque, change := 0, 0
	ici, lang := dossierBundle(), decrire(jeu).Langue
	compare := complet(ici) && versionDe(ici) == decrire(jeu).Version
	for _, n := range l {
		i, e := os.Stat(sous(jeu, n))
		if e != nil {
			manque++
			continue
		}
		if !compare {
			continue
		}
		src := sous(filepath.Join(ici, "langues", lang), n)
		if lang == "fr" || !existe(src) {
			src = sous(filepath.Join(ici, "fichiers"), n)
		}
		if s, e := os.Stat(src); e == nil && s.Size() != i.Size() {
			change++
		}
	}
	switch {
	case existe(filepath.Join(jeu, dossierPause)):
		aj("cFichiers", false, "", "cEnPause", "")
	case len(l) == 0:
		aj("cFichiers", false, "", "cAbsent", "")
	default:
		aj("cFichiers", manque+change == 0, "cFichiersOui", "cFichiersNon", nombreTexte(manque+change))
	}
	v := versionVise(jeu)
	ini := strings.ToLower(lire(filepath.Join(jeu, "vise.ini")))
	aj("cVise", v != "" && ini != "", "cViseOui", "cViseNon", v)
	if v != "" && ini != "" {
		aj("cScripts", scriptsAllumes(jeu), "cScriptsOui", "cScriptsNon", "")
	}
	switch nomJeu(jeu) {
	case "Coroq":
		h := strings.ReplaceAll(filepath.Join(jeu, "vise_coroq_hook.dll"), `\`, `\\`)
		on := regexp.MustCompile(`"scriptHooks"\s*:\s*\[[^\]]*\]`).FindString(lire(coroqReglages()))
		aj("cListe", strings.Contains(on, h) && existe(filepath.Join(jeu, "vise_coroq_hook.dll")), "cListeOui", "cListeNon", "Coroq")
	case "Tequila":
		aj("cListe", existe(filepath.Join(jeu, "mods", "bundle_vice_tequila.dll")) && !existe(filepath.Join(jeu, "mods", "all-off.txt")), "cListeOui", "cListeNon", "Tequila")
	default:
		aj("cListe", existe(filepath.Join(jeu, "xinput1_4.dll")), "cListeOui", "cListeNon", nomJeu(jeu))
	}
	aj("cVieux", !existe(filepath.Join(jeu, "scripts", "drug_tile.luau")), "cVieuxOui", "cVieuxNon", "")
	n := 0
	for _, x := range strings.Split(lire(filepath.Join(jeu, "vise.log")), "\n") {
		if reErreur.MatchString(x) {
			n++
		}
	}
	aj("cErreurs", n == 0, "cErreursOui", "cErreursNon", nombreTexte(n))
	return r
}
