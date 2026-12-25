package main

// Vice Empire garde ses labos, ses stocks et son niveau dans le dossier du launcher du jeu, pas dans la sauvegarde :
// en changeant de launcher, il repart de zéro. Ici, on reprend cette progression.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var reProgres = regexp.MustCompile(`^(drug_(dealer|trap|dropoff|plug|plugs|orders|journal|cook|grow|streets|ui)|vente_armes|bhm)\.json$`)

func donneesJeu(jeu string) string { return filepath.Join(jeu, "scripts", ".data") }

// La date de la dernière partie avec Vice Empire dans ce dossier ("" : jamais joué ici).
func progres(jeu string) string {
	i, e := os.Stat(filepath.Join(donneesJeu(jeu), "drug_dropoff.json"))
	if e != nil {
		return ""
	}
	return i.ModTime().Format("2006-01-02")
}
func reprendreProgression(de, vers string) error {
	l, e := os.ReadDir(donneesJeu(de))
	if e != nil {
		return e
	}
	garde := filepath.Join(donnees(), "Progression mise de côté", time.Now().Format("2006-01-02 15h04m05"))
	for _, f := range l {
		if f.IsDir() || !reProgres.MatchString(f.Name()) {
			continue
		}
		b := filepath.Join(donneesJeu(vers), f.Name())
		if existe(b) { // ce qui est remplacé n'est jamais perdu
			if e = copier(b, filepath.Join(garde, f.Name())); e != nil {
				return e
			}
		}
		if e = copier(filepath.Join(donneesJeu(de), f.Name()), b); e != nil {
			return e
		}
	}
	return nil
}

// Première installation dans ce launcher : la progression la plus récente d'un autre vient avec.
func amenerProgression(t *Tache, jeu string) {
	if progres(jeu) != "" {
		return
	}
	de, nom, date := "", "", ""
	for _, j := range jeux {
		if !strings.EqualFold(j.Dossier, jeu) && j.Progres > date {
			de, nom, date = j.Dossier, j.Nom, j.Progres
		}
	}
	if de != "" && reprendreProgression(de, jeu) == nil {
		t.dire(strings.ReplaceAll(tr("progresPris"), "{1}", nom))
	}
}
