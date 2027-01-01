package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	Version = "2.0.2"
	Titre   = "Bundle Vice"
)

//go:embed web
var fichiersWeb embed.FS

var textes map[string]map[string]string // [clé][langue]

func tr(cle string) string {
	if t := textes[cle][regl.Langue]; t != "" {
		return t
	}
	return textes[cle]["en"]
}

type etatComplet struct {
	Reglages   Reglages     `json:"reglages"`
	Jeux       []Jeu        `json:"jeux"`
	Bundle     string       `json:"bundle"` // version du dossier
	Enligne    string       `json:"enligne"`
	Relais     bool         `json:"relais"`
	Launcher   string       `json:"launcher"`
	Redemarrer bool         `json:"redemarrer"`
	Tache      *Tache       `json:"tache"`
	Copie      bool         `json:"copieLa"`
	Sauves     []Sauvegarde `json:"sauves"`
	Attente    bool         `json:"sauveAttente"`
	Bonus      []EtatBonus  `json:"bonus"`
}

var (
	enligne string
	jeux    = []Jeu{}
	taille  int64 // celle du launcher au démarrage : si elle change, une mise à jour l'a remplacé
)

func tailleExe() int64 {
	e, _ := os.Executable()
	if i, x := os.Stat(e); x == nil {
		return i.Size()
	}
	return 0
}
func rafraichir() {
	jeux = chercherJeux()
	bon := false
	for _, j := range jeux {
		bon = bon || strings.EqualFold(j.Dossier, regl.Jeu)
	}
	if !bon {
		regl.Jeu = ""
		if len(jeux) > 0 {
			regl.Jeu = jeux[0].Dossier
		}
	}
	if regl.Jeu != "" {
		ramasser(regl.Jeu)
	}
}
func etat() etatComplet {
	verrou.Lock()
	var t *Tache
	if tache != nil {
		c := *tache
		c.Journal = append([]string{}, c.Journal...)
		t = &c
	}
	verrou.Unlock()
	return etatComplet{Reglages: regl, Jeux: jeux, Bundle: versionDe(dossierBundle()), Enligne: enligne, Relais: relais() != "", Launcher: Version,
		Redemarrer: taille != 0 && tailleExe() != 0 && tailleExe() != taille, Tache: t, Copie: estDossier(filepath.Join(donnees(), "Copie")), Sauves: sauvesDe(regl.Jeu), Attente: regl.Jeu != "" && sauveAttente(regl.Jeu), Bonus: etatsBonus(jeux)}
}

type demande struct {
	Langue string          `json:"langue"`
	Mod    string          `json:"mod"`
	Jeu    string          `json:"jeu"`
	Cle    string          `json:"cle"`
	Oui    bool            `json:"oui"`
	Nom    string          `json:"nom"`
	Bug    Bug             `json:"bug"`
	_      json.RawMessage `json:"-"`
}

var un sync.Mutex // une demande à la fois, sauf la lecture de l'état

func traiter(quoi string, d demande) any {
	if quoi == "etat" {
		return etat()
	}
	un.Lock()
	defer un.Unlock()
	jeu := regl.Jeu
	occupe := map[string]string{"erreur": "occupe"}
	lance := func(b bool) any {
		if !b {
			return occupe
		}
		return etat()
	}
	switch quoi {
	case "chercher":
		rafraichir()
	case "langue":
		if textes["jouer"][d.Langue] != "" {
			if regl.LangueMod == regl.Langue {
				regl.LangueMod = d.Langue
			}
			regl.Langue = d.Langue
		}
		if textes["jouer"][d.Mod] != "" {
			regl.LangueMod = d.Mod
		}
		garderReglages()
	case "jeu":
		for _, j := range jeux {
			if j.Dossier == d.Jeu {
				regl.Jeu = d.Jeu
				garderReglages()
			}
		}
	case "dossier":
		p := choisirDossier(tr("choisirTitre"))
		if p == "" {
			return map[string]string{"erreur": ""}
		}
		j := dossierJeu(p)
		if j == "" {
			return map[string]string{"erreur": "pasDeJeu"}
		}
		regl.Dossiers = append(regl.Dossiers, p)
		regl.Jeu = j
		garderReglages()
		rafraichir()
	case "option":
		switch d.Cle {
		case "auto":
			regl.Auto = d.Oui
		case "copie":
			regl.Copie = d.Oui
		case "kerosene":
			regl.Kerosene = d.Oui
		case "photos":
			regl.Photos = d.Oui
		case "sombre":
			regl.Sombre = d.Oui
			barreTitre(d.Oui)
		case "pause":
			if jeuOuvert() {
				return map[string]string{"erreur": "jeuOuvert"}
			}
			var e error
			if d.Oui {
				e = pauser(jeu)
			} else {
				e = reprendre(jeu)
			}
			rafraichir()
			if e != nil {
				return map[string]string{"erreur": "pauseRatee"}
			}
		}
		garderReglages()
	case "progression":
		if jeuOuvert() {
			return map[string]string{"erreur": "jeuOuvert"}
		}
		for _, j := range jeux {
			if j.Dossier == d.Jeu && j.Dossier != jeu && j.Progres != "" {
				if reprendreProgression(j.Dossier, jeu) != nil {
					return map[string]string{"erreur": "pauseRatee"}
				}
				rafraichir()
				return etat()
			}
		}
		return map[string]string{"erreur": "inconnu"}
	case "sauvegarde":
		if e := changerSauvegarde(jeu, d.Cle, d.Nom); e != "" {
			return map[string]string{"erreur": e}
		}
		rafraichir()
	case "installer", "retirer", "retour":
		if jeu == "" {
			return map[string]string{"erreur": "pasDeJeu"}
		}
		f := map[string]func(*Tache, string) int{"installer": faireInstallation, "retirer": faireRetrait, "retour": faireRetour}[quoi]
		return lance(lancerTache(quoi, func(t *Tache) int { c := f(t, jeu); rafraichir(); return c }))
	case "bonus": // cle : voir, installer, retirer, page ; nom : le mod
		switch d.Cle {
		case "voir":
			go lireEnligne()
		case "page":
			if b, ok := trouverBonus(d.Nom); ok {
				ouvrir(github() + "/" + b.Depot)
			}
		case "installer", "retirer":
			if _, ok := trouverBonus(d.Nom); !ok {
				return map[string]string{"erreur": "inconnu"}
			}
			ou := ""
			for _, j := range jeux { // un lanceur que le launcher a trouvé, jamais un autre dossier
				if j.Dossier == d.Jeu {
					ou = j.Dossier
				}
			}
			if ou == "" {
				return map[string]string{"erreur": "pasDeJeu"}
			}
			f, id := faireBonus, d.Nom
			if d.Cle == "retirer" {
				f = retirerBonus
			}
			return lance(lancerTache("bonus", func(t *Tache) int { return f(t, ou, id) }))
		}
	case "verifier":
		if jeu == "" {
			return map[string]string{"erreur": "pasDeJeu"}
		}
		return verifier(jeu)
	case "jouer":
		if !jeuOuvert() && len(fiche(jeu)) > 0 { // un lanceur peut les avoir recoupés depuis l'installation
			rallumerScripts(jeu)
		}
		p := exeLanceur(jeu)
		if p == "" || lancerExe(p) != nil {
			return map[string]string{"erreur": "pasLance"}
		}
	case "ouvrir":
		switch d.Cle {
		case "mod":
			ouvrir(jeu)
		case "journal":
			if f := filepath.Join(jeu, "vise.log"); existe(f) {
				blocNotes(f)
			} else {
				return map[string]string{"erreur": "pasDeJournal"}
			}
		case "licences":
			ouvrir(filepath.Join(dossierBundle(), "licences"))
		case "github":
			ouvrir(github() + "/" + Depot)
		case "don":
			ouvrir("https://www.paypal.com/donate/?hosted_button_id=QL7DS33CH5YCA")
		case "traduction":
			os.MkdirAll(dossierTraduction(), 0o755)
			ouvrir(dossierTraduction())
		default:
			for _, r := range regl.Rapports { // seulement une adresse que le launcher connaît
				if r.Url == d.Cle {
					ouvrir(r.Url)
				}
			}
		}
	case "apercu":
		return map[string]string{"texte": faireRapport(jeu, d.Bug)}
	case "bug":
		if strings.TrimSpace(d.Bug.Quoi) == "" {
			return map[string]string{"erreur": "bugVide"}
		}
		return envoyerBug(jeu, d.Bug)
	case "suivre":
		suivreRapports()
	case "traduire":
		return map[string]string{"erreur": creerTraduction(d.Nom)}
	case "controler":
		return controlerTraduction(d.Nom)
	case "envoyerTraduction":
		return map[string]string{"erreur": envoyerTraduction(d.Nom)}
	default:
		return map[string]string{"erreur": "inconnu"}
	}
	return etat()
}

func serveur() string {
	b := make([]byte, 16)
	rand.Read(b)
	secret := hex.EncodeToString(b)
	racine, _ := fs.Sub(fichiersWeb, "web")
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	hote := l.Addr().String()
	m := http.NewServeMux()
	m.Handle("/"+secret+"/", http.StripPrefix("/"+secret, http.FileServer(http.FS(racine))))
	m.HandleFunc("/"+secret+"/{$}", func(w http.ResponseWriter, _ *http.Request) { // déjà de nuit au premier affichage : pas d'éclair clair
		b, _ := fichiersWeb.ReadFile("web/index.html")
		s := string(b)
		if regl.Sombre {
			s = strings.Replace(s, "<html ", `<html class="nuit" `, 1)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, s)
	})
	m.HandleFunc("/"+secret+"/api/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("X-Launcher") != "1" {
			http.Error(w, "non", 403)
			return
		}
		var d demande
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&d)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(traiter(strings.TrimPrefix(r.URL.Path, "/"+secret+"/api/"), d))
	})
	s := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != hote { // jamais depuis une page web
			http.Error(w, "non", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self'")
		w.Header().Set("Cache-Control", "no-store")
		m.ServeHTTP(w, r)
	})}
	go s.Serve(l)
	return "http://" + hote + "/" + secret + "/"
}

func main() {
	b, _ := fichiersWeb.ReadFile("web/textes.json")
	if e := json.Unmarshal(b, &textes); e != nil {
		panic(e)
	}
	if !seul() {
		return
	}
	taille = tailleExe()
	chargerReglages()
	rafraichir()
	go func() { _, enligne = derniereVersion() }()
	fenetre(serveur())
}
