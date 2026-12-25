package main

// Les sauvegardes du mod. Vice Empire est dans des fichiers à côté du mod ; les autres applis sont dans la partie du jeu, que seul
// le mod peut changer : on lui laisse un ordre, et il range l'ancienne dans « copie » au prochain lancement.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Sauvegarde struct {
	Id   string `json:"id"`
	Date string `json:"date"`
}

var reSauve = regexp.MustCompile(`^\d{8}-\d{6}$`)

func dossierSauves(jeu string) string {
	return filepath.Join(donnees(), "Sauvegardes du mod", nettoyerNom(jeu))
}
func nettoyerNom(p string) string {
	return strings.Trim(regexp.MustCompile(`[^A-Za-z0-9]+`).ReplaceAllString(p, "_"), "_")
}
func fichierCore(jeu string) string { return filepath.Join(donneesJeu(jeu), "vice_core.json") }
func lireCore(jeu string) (map[string]any, error) {
	m := map[string]any{}
	t := lire(fichierCore(jeu))
	if strings.TrimSpace(t) == "" {
		return m, nil
	}
	return m, json.Unmarshal([]byte(t), &m)
}
func ecrireCore(jeu string, m map[string]any) error {
	b, e := json.Marshal(m)
	if e != nil {
		return e
	}
	os.MkdirAll(donneesJeu(jeu), 0o755)
	f := fichierCore(jeu)
	if e = os.WriteFile(f+".neuf", b, 0o644); e != nil {
		return e
	}
	return os.Rename(f+".neuf", f)
}

// Le mod a rendu l'ancienne partie : elle rejoint les fichiers de Vice Empire mis de côté avec elle.
func ramasser(jeu string) {
	m, e := lireCore(jeu)
	c, _ := m["copie"].(string)
	if e != nil || c == "" || jeuOuvert() {
		return
	}
	id, texte, _ := strings.Cut(c, "|")
	if d := filepath.Join(dossierSauves(jeu), id); reSauve.MatchString(id) && estDossier(d) {
		if os.WriteFile(filepath.Join(d, "partie.txt"), []byte(texte), 0o644) != nil {
			return
		}
	}
	delete(m, "copie")
	ecrireCore(jeu, m)
}

func sauveAttente(jeu string) bool {
	m, _ := lireCore(jeu)
	o, _ := m["ordre"].(string)
	return o != ""
}
func sauvesDe(jeu string) []Sauvegarde {
	r := []Sauvegarde{}
	l, _ := os.ReadDir(dossierSauves(jeu))
	for _, f := range l {
		if t, e := time.ParseInLocation("20060102-150405", f.Name(), time.Local); e == nil && f.IsDir() {
			r = append(r, Sauvegarde{f.Name(), t.Format("2006-01-02 15:04")})
		}
	}
	sort.Slice(r, func(a, b int) bool { return r[a].Id > r[b].Id })
	return r
}

// quoi : "nouvelle" (l'actuelle est gardée), "zero" (l'actuelle est supprimée), "reprendre" et "supprimer" (celle de id).
func changerSauvegarde(jeu, quoi, id string) string {
	if jeuOuvert() {
		return "jeuOuvert"
	}
	j := decrire(jeu)
	if !j.Installe || j.Pause {
		return "sauvePas"
	}
	ramasser(jeu)
	ancienne := filepath.Join(dossierSauves(jeu), id)
	if quoi == "reprendre" || quoi == "supprimer" {
		if !reSauve.MatchString(id) || !estDossier(ancienne) {
			return "inconnu"
		}
	}
	if quoi == "supprimer" {
		if m, _ := lireCore(jeu); strings.HasPrefix(texteDe(m["ordre"]), "zero|"+id) || strings.HasPrefix(texteDe(m["ordre"]), "charger|"+id) {
			return "sauveAttente" // le jeu doit encore y ranger la partie
		}
		if os.RemoveAll(ancienne) != nil {
			return "pauseRatee"
		}
		return ""
	}
	if sauveAttente(jeu) {
		return "sauveAttente"
	}
	m, e := lireCore(jeu)
	if e != nil {
		return "pauseRatee"
	}
	neuf := time.Now().Format("20060102-150405")
	d := filepath.Join(dossierSauves(jeu), neuf)
	if existe(d) {
		return "occupe"
	}
	// d'abord une copie de tout ; rien n'est enlevé tant qu'elle n'est pas complète
	if e = os.MkdirAll(d, 0o755); e != nil {
		return "pauseRatee"
	}
	noms := []string{}
	l, _ := os.ReadDir(donneesJeu(jeu))
	for _, f := range l {
		if !f.IsDir() && reProgres.MatchString(f.Name()) {
			if copier(filepath.Join(donneesJeu(jeu), f.Name()), filepath.Join(d, f.Name())) != nil {
				os.RemoveAll(d)
				return "pauseRatee"
			}
			noms = append(noms, f.Name())
		}
	}
	remettre := func() string {
		for _, n := range noms {
			copier(filepath.Join(d, n), filepath.Join(donneesJeu(jeu), n))
		}
		os.RemoveAll(d)
		return "pauseRatee"
	}
	for _, n := range noms {
		if os.Remove(filepath.Join(donneesJeu(jeu), n)) != nil {
			return remettre()
		}
	}
	ordre := "zero|" + neuf + "|"
	if quoi == "reprendre" {
		l, _ = os.ReadDir(ancienne)
		for _, f := range l {
			if reProgres.MatchString(f.Name()) && copier(filepath.Join(ancienne, f.Name()), filepath.Join(donneesJeu(jeu), f.Name())) != nil {
				return remettre()
			}
		}
		b, _ := os.ReadFile(filepath.Join(ancienne, "partie.txt"))
		ordre = "charger|" + neuf + "|" + string(b)
	}
	m["ordre"] = ordre
	if ecrireCore(jeu, m) != nil {
		return remettre()
	}
	if quoi == "reprendre" {
		os.RemoveAll(ancienne)
	} else if quoi == "zero" {
		os.RemoveAll(d) // la copie que rendra le jeu sera oubliée aussi
	}
	return ""
}
func texteDe(v any) string { s, _ := v.(string); return s }
