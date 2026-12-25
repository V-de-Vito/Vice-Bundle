package main

// Aider quelqu'un à traduire le mod : son fichier, le contrôle, l'envoi. (Les règles : outils_dev/fichiers_traducteurs.py)

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
)

func dossierTraduction() string {
	for _, d := range append(dossiersPerso()[min(1, len(dossiersPerso())):], donnees()) {
		if estDossier(d) {
			return filepath.Join(d, "Bundle Vice - Traduction")
		}
	}
	return filepath.Join(donnees(), "Traduction")
}

var reNomLangue = regexp.MustCompile(`[^\p{L}\d ()_-]+`)

func fichierLangue(nom string) string {
	n := strings.TrimSpace(reNomLangue.ReplaceAllString(nom, ""))
	if n == "" {
		return ""
	}
	return filepath.Join(dossierTraduction(), n+".txt")
}
func modele() string {
	d := filepath.Join(dossierBundle(), "TRANSLATE - TRADUCTION")
	return filepath.Join(d, "TEMPLATE - English.txt")
}

// "" si tout va bien, sinon la clé du problème.
func creerTraduction(nom string) string {
	f := fichierLangue(nom)
	if f == "" {
		return "trNom"
	}
	if !existe(f) {
		t := lire(modele())
		if t == "" {
			return "trModele"
		}
		t = strings.Replace(t, "Language:", "Language: "+strings.TrimSuffix(filepath.Base(f), ".txt"), 1)
		os.MkdirAll(filepath.Dir(f), 0o755)
		if os.WriteFile(f, []byte("\ufeff"+t), 0o644) != nil {
			return "trEcrire"
		}
	}
	blocNotes(f)
	return ""
}

type Bilan struct {
	Faits  int      `json:"faits"`
	Total  int      `json:"total"`
	Fautes []string `json:"fautes"`
	Erreur string   `json:"erreur"`
}

var (
	reTexte  = regexp.MustCompile(`(?m)^\[([0-9a-f]{7})\][^\n]*\nEN:([^\n]*)\nTR:([^\n]*)`)
	reSigne  = regexp.MustCompile(`%%|%-?[\d.]*[a-zA-Z]|%\d`)
	reAccol  = regexp.MustCompile(`\{\d+\}|\\[nt]`)
	comptage = []string{";", "|", "~", "#"}
)

func signes(s string) []any {
	a := reSigne.FindAllString(s, -1)
	b := reAccol.FindAllString(s, -1)
	sort.Strings(b)
	r := []any{strings.Join(a, " "), strings.Join(b, " ")}
	for _, c := range comptage {
		r = append(r, strings.Count(s, c))
	}
	return r
}
func controlerTraduction(nom string) Bilan {
	f := fichierLangue(nom)
	if f == "" || !existe(f) {
		return Bilan{Erreur: "trPasEncore"}
	}
	t := strings.ReplaceAll(lire(f), "\r", "")
	b := Bilan{Fautes: []string{}}
	for _, m := range reTexte.FindAllStringSubmatch(t, -1) {
		b.Total++
		en, tr := strings.TrimSpace(m[2]), strings.TrimSpace(m[3])
		if tr == "" {
			continue
		}
		if !reflect.DeepEqual(signes(en), signes(tr)) {
			b.Fautes = append(b.Fautes, en+"  →  "+tr)
			continue
		}
		b.Faits++
	}
	if b.Total == 0 {
		b.Erreur = "trAbime"
	}
	return b
}
func envoyerTraduction(nom string) string {
	f := fichierLangue(nom)
	if f == "" || !existe(f) {
		return "trPasEncore"
	}
	n := strings.TrimSuffix(filepath.Base(f), ".txt")
	ouvrir(github() + "/" + Depot + "/issues/new?title=" + url.QueryEscape("Translation: "+n) + "&body=" + url.QueryEscape(tr("glisseTrad")+"\n"))
	montrer(f)
	return ""
}
