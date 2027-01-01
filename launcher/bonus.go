package main

// Les mods bonus : des mods d'autres auteurs, pris sur leur propre page GitHub (jamais copiés dans le bundle).
// Deux sortes : ceux qui ne sont que des fichiers de plugins (posés dans « plugins », à côté de VISE), et ceux qui ont
// leur propre installateur (téléchargés dans les données du launcher, puis leur installateur s'ouvre).

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Bonus struct {
	Id      string `json:"id"`
	Nom     string `json:"nom"`
	Auteur  string `json:"auteur"`
	Licence string `json:"licence"`
	Depot   string `json:"depot"`
	Sorte   string `json:"sorte"` // plugins : fichiers posés dans « plugins » ; installateur : le sien s'ouvre
	asset   *regexp.Regexp
	garder  *regexp.Regexp // dans le zip : ce qui va dans « plugins » (sorte plugins)
	lanceur string         // dans le zip : l'installateur à ouvrir (sorte installateur)
	retrait string         // son désinstallateur, s'il en a un à part
}

var BONUS = []Bonus{
	{Id: "armes", Nom: "Special Weapons Buyable", Auteur: "Solilord", Licence: "MIT", Depot: "Solilord/special-weapons-buyable", Sorte: "plugins",
		asset: regexp.MustCompile(`(?i)^special-weapons-buyable.*\.zip$`), garder: regexp.MustCompile(`(?i)^plugins/[^/]+\.(asi|ini)$`)},
	{Id: "realguns", Nom: "Realistic Guns", Auteur: "Back2Back", Licence: "", Depot: "FnafguyBE/realistic-guns-by-back2back", Sorte: "installateur",
		asset: regexp.MustCompile(`(?i)^realistic_guns_v[\d.]+_by_back2back\.zip$`), lanceur: `(?i)\.exe$`},
	{Id: "outfitters", Nom: "Leonida Outfitters", Auteur: "SirReborn", Licence: "", Depot: "SirReborn/leonida-outfitters", Sorte: "installateur",
		asset: regexp.MustCompile(`(?i)^leonida-outfitters-[\d.]+\.zip$`), lanceur: `(?i)^install\.bat$`, retrait: "Uninstall.bat"},
	{Id: "gore", Nom: "Enhanced Gore", Auteur: "ChuangHoward902", Licence: "", Depot: "ChuangHoward902/gta6-enhanced-gore", Sorte: "plugins",
		asset: regexp.MustCompile(`(?i)^enhancedgore-[\d.]+\.zip$`), garder: regexp.MustCompile(`(?i)^mods/[^/]+\.asi$`)},
}

// Ce que l'interface montre d'un mod bonus.
type EtatBonus struct {
	Bonus
	Installe map[string]string `json:"installe"` // dossier du lanceur -> version posée (ou installateur ouvert pour lui)
	Enligne  string            `json:"enligne"`  // la dernière publiée ; « » : pas encore su (ou pas d'internet)
}

type publiee struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Nom    string `json:"name"`
		Url    string `json:"browser_download_url"`
		Taille int64  `json:"size"`
		Digest string `json:"digest"` // « sha256:... », quand GitHub le donne
	} `json:"assets"`
}

var (
	enligneBonus = map[string]publiee{}
	lu           time.Time
	verrouBonus  sync.Mutex
)

func apiGithub() string {
	if os.Getenv("VB_GITHUB") != "" {
		return github() + "/api"
	}
	return "https://api.github.com"
}

// La dernière version de chacun, au plus une fois toutes les dix minutes.
func lireEnligne() {
	verrouBonus.Lock()
	if time.Since(lu) < 10*time.Minute {
		verrouBonus.Unlock()
		return
	}
	lu = time.Now()
	verrouBonus.Unlock()
	var g sync.WaitGroup
	for _, b := range BONUS {
		g.Add(1)
		go func(b Bonus) {
			defer g.Done()
			r, e := demander(apiGithub() + "/repos/" + b.Depot + "/releases/latest")
			if e != nil {
				return
			}
			defer r.Body.Close()
			var p publiee
			if r.StatusCode == 200 && json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&p) == nil && p.Tag != "" {
				verrouBonus.Lock()
				enligneBonus[b.Id] = p
				verrouBonus.Unlock()
			}
		}(b)
	}
	g.Wait()
	verrouBonus.Lock()
	if len(enligneBonus) == 0 {
		lu = time.Time{} // pas d'internet : on réessaiera
	}
	verrouBonus.Unlock()
}

func numero(tag string) string { return strings.TrimPrefix(strings.TrimPrefix(tag, "v"), "V") }

// Où un mod bonus est noté : pour ceux de « plugins », dans le dossier du jeu ; pour les autres, dans les données.
func ficheBonus(jeu string) string { return filepath.Join(jeu, "plugins", "bundle-vice-bonus.json") }
func ficheAutres() string          { return filepath.Join(donnees(), "Mods bonus", "lances.json") }

type notes map[string]struct {
	Version  string   `json:"version"`
	Fichiers []string `json:"fichiers,omitempty"`
}

func lireNotes(f string) notes {
	n := notes{}
	json.Unmarshal([]byte(lire(f)), &n)
	return n
}
func ecrireNotes(f string, n notes) error {
	os.MkdirAll(filepath.Dir(f), 0o755)
	b, _ := json.MarshalIndent(n, "", " ")
	if e := os.WriteFile(f+".neuf", b, 0o644); e != nil {
		return e
	}
	return os.Rename(f+".neuf", f)
}

func dossierAutre(b Bonus) string { return filepath.Join(donnees(), "Mods bonus", b.Id) }

func etatsBonus(liste []Jeu) []EtatBonus {
	var r []EtatBonus
	a := lireNotes(ficheAutres())
	par := map[string]notes{}
	for _, j := range liste {
		par[j.Dossier] = lireNotes(ficheBonus(j.Dossier))
	}
	verrouBonus.Lock()
	defer verrouBonus.Unlock()
	for _, b := range BONUS {
		x := EtatBonus{Bonus: b, Enligne: numero(enligneBonus[b.Id].Tag), Installe: map[string]string{}}
		for _, j := range liste {
			v := a[b.Id+"|"+j.Dossier].Version
			if b.Sorte == "plugins" {
				v = par[j.Dossier][b.Id].Version
				for _, f := range par[j.Dossier][b.Id].Fichiers { // effacé à la main : plus installé
					if !existe(sous(j.Dossier, f)) {
						v = ""
					}
				}
			} else if v != "" && !existe(filepath.Join(dossierAutre(b), v)) {
				v = ""
			}
			if v != "" {
				x.Installe[j.Dossier] = v
			}
		}
		r = append(r, x)
	}
	return r
}

func trouverBonus(id string) (Bonus, bool) {
	for _, b := range BONUS {
		if b.Id == id {
			return b, true
		}
	}
	return Bonus{}, false
}

// Télécharge le zip de la dernière version dans `vers` ; vérifie son empreinte quand GitHub la donne.
func telechargerBonus(t *Tache, b Bonus, vers string) (string, error) {
	lireEnligne()
	verrouBonus.Lock()
	p := enligneBonus[b.Id]
	verrouBonus.Unlock()
	if p.Tag == "" {
		return "", errors.New(tr("sansInternet"))
	}
	i := -1
	for k, a := range p.Assets {
		if b.asset.MatchString(a.Nom) {
			i = k
			break
		}
	}
	if i < 0 {
		return "", errors.New(tr("bonusSansFichier"))
	}
	a := p.Assets[i]
	if !strings.HasPrefix(a.Url, "https://github.com/"+b.Depot+"/releases/download/") && os.Getenv("VB_GITHUB") == "" {
		return "", errors.New(tr("telechargementRate")) // seulement depuis la page de l'auteur
	}
	q, _ := http.NewRequest("GET", a.Url, nil)
	q.Header.Set("User-Agent", "Bundle-Vice-Launcher")
	r, e := (&http.Client{Timeout: 60 * time.Minute}).Do(q)
	if e != nil {
		return "", errors.New(tr("sansInternet"))
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "", fmt.Errorf("%s (%d)", tr("telechargementRate"), r.StatusCode)
	}
	os.MkdirAll(filepath.Dir(vers), 0o755)
	w, e := os.Create(vers)
	if e != nil {
		return "", e
	}
	h := sha256.New()
	var n int64
	buf := make([]byte, 1<<17)
	for {
		k, x := r.Body.Read(buf)
		if k > 0 {
			if _, y := w.Write(buf[:k]); y != nil {
				w.Close()
				return "", y
			}
			h.Write(buf[:k])
			n += int64(k)
			if a.Taille > 0 {
				t.avance(1, 5+int(n*80/a.Taille))
			}
		}
		if x == io.EOF {
			break
		}
		if x != nil {
			w.Close()
			return "", errors.New(tr("sansInternet"))
		}
	}
	w.Close()
	if d := strings.TrimPrefix(a.Digest, "sha256:"); d != a.Digest && !strings.EqualFold(d, hex.EncodeToString(h.Sum(nil))) {
		os.Remove(vers)
		return "", errors.New(tr("telechargementRate"))
	}
	return numero(p.Tag), nil
}

// Installer ou mettre à jour un mod bonus.
func faireBonus(t *Tache, jeu, id string) int {
	b, ok := trouverBonus(id)
	if !ok {
		return 9
	}
	if jeuOuvert() {
		t.dire(tr("jeuOuvert"))
		return 3
	}
	if jeu == "" {
		t.dire(tr("pasDeJeu"))
		return 9
	}
	if b.Sorte == "plugins" && versionVise(jeu) == "" && !existe(filepath.Join(jeu, "vise_core.dll")) {
		t.dire(tr("bonusSansVise"))
		return 9
	}
	t.dire(tr("telecharge") + " " + b.Nom)
	temp := filepath.Join(donnees(), "Mods bonus", "temp-"+b.Id+".zip")
	defer os.Remove(temp)
	v, e := telechargerBonus(t, b, temp)
	if e != nil {
		t.dire(e.Error())
		return 6
	}
	if b.Sorte == "plugins" {
		return poserPlugins(t, b, jeu, temp, v)
	}
	// installateur : extrait dans son dossier, puis il s'ouvre ; c'est lui qui pose le mod
	d := filepath.Join(dossierAutre(b), v)
	if !existe(d) {
		x := d + ".temp"
		os.RemoveAll(x)
		if e = extraire(temp, x); e != nil {
			t.dire(e.Error())
			return 6
		}
		if e = os.Rename(x, d); e != nil {
			t.dire(e.Error())
			return 6
		}
	}
	a := lireNotes(ficheAutres())
	a[b.Id+"|"+jeu] = struct {
		Version  string   `json:"version"`
		Fichiers []string `json:"fichiers,omitempty"`
	}{Version: v}
	ecrireNotes(ficheAutres(), a)
	t.avance(1, 95)
	return ouvrirInstallateur(t, b, d, false)
}

// Ouvre l'installateur (ou le désinstallateur) d'un mod qui a le sien.
func ouvrirInstallateur(t *Tache, b Bonus, d string, retrait bool) int {
	var f string
	if retrait && b.retrait != "" {
		f = chercherFichier(d, regexp.MustCompile(`(?i)^`+regexp.QuoteMeta(b.retrait)+`$`))
	} else {
		f = chercherFichier(d, regexp.MustCompile(b.lanceur))
	}
	if f == "" || lancerExe(f) != nil {
		t.dire(tr("bonusPasOuvert"))
		return 7
	}
	t.dire(tr("bonusOuvert"))
	return 0
}

// Le premier fichier de ce nom, dans le dossier ou un sous-dossier.
func chercherFichier(d string, re *regexp.Regexp) string {
	var r string
	filepath.WalkDir(d, func(p string, e os.DirEntry, x error) error {
		if x == nil && r == "" && !e.IsDir() && re.MatchString(e.Name()) {
			r = p
		}
		return nil
	})
	return r
}

// Pose les fichiers de « plugins » d'un zip. Un réglage (.ini) déjà là est gardé : ce sont ceux du joueur.
func poserPlugins(t *Tache, b Bonus, jeu, f, v string) int {
	z, e := zip.OpenReader(f)
	if e != nil {
		t.dire(tr("telechargementRate"))
		return 6
	}
	defer z.Close()
	var poses []string
	for _, x := range z.File {
		n := strings.ReplaceAll(x.Name, `\`, "/")
		if i := strings.Index(n, "/"); i > 0 && !b.garder.MatchString(n) && b.garder.MatchString(n[i+1:]) {
			n = n[i+1:] // un zip qui a un dossier de plus autour
		}
		if !b.garder.MatchString(n) {
			continue
		}
		nom := path.Base(n)
		rel := filepath.Join("plugins", nom)
		dest := filepath.Join(jeu, rel)
		if strings.HasSuffix(strings.ToLower(nom), ".ini") && existe(dest) {
			continue
		}
		a, e := x.Open()
		if e != nil {
			t.dire(e.Error())
			return 6
		}
		os.MkdirAll(filepath.Dir(dest), 0o755)
		w, e := os.Create(dest + ".neuf")
		if e == nil {
			_, e = io.Copy(w, a)
			if y := w.Close(); e == nil {
				e = y
			}
		}
		a.Close()
		if e == nil {
			e = os.Rename(dest+".neuf", dest)
		}
		if e != nil {
			os.Remove(dest + ".neuf")
			t.dire(e.Error())
			return 6
		}
		poses = append(poses, rel)
	}
	if len(poses) == 0 {
		t.dire(tr("bonusSansFichier"))
		return 6
	}
	n := lireNotes(ficheBonus(jeu))
	vieux := n[b.Id].Fichiers
	for _, p := range vieux { // garder la liste entière : les réglages d'avant en font partie
		if !contient(poses, p) && existe(sous(jeu, p)) {
			poses = append(poses, p)
		}
	}
	n[b.Id] = struct {
		Version  string   `json:"version"`
		Fichiers []string `json:"fichiers,omitempty"`
	}{Version: v, Fichiers: poses}
	if e = ecrireNotes(ficheBonus(jeu), n); e != nil {
		t.dire(e.Error())
		return 6
	}
	t.dire(tr("bonusPose"))
	return 0
}

func contient(l []string, s string) bool {
	for _, x := range l {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// Retirer : les fichiers posés vont à la corbeille (sorte plugins) ; sinon le désinstallateur du mod s'ouvre.
func retirerBonus(t *Tache, jeu, id string) int {
	b, ok := trouverBonus(id)
	if !ok {
		return 9
	}
	if jeuOuvert() {
		t.dire(tr("jeuOuvert"))
		return 3
	}
	if b.Sorte != "plugins" {
		a := lireNotes(ficheAutres())
		cle := b.Id + "|" + jeu
		d := filepath.Join(dossierAutre(b), a[cle].Version)
		if a[cle].Version == "" || !existe(d) {
			t.dire(tr("bonusPasOuvert"))
			return 7
		}
		delete(a, cle)
		ecrireNotes(ficheAutres(), a)
		return ouvrirInstallateur(t, b, d, true)
	}
	n := lireNotes(ficheBonus(jeu))
	var l []string
	for _, f := range n[b.Id].Fichiers {
		if p := sous(jeu, f); existe(p) {
			l = append(l, p)
		}
	}
	if len(l) > 0 {
		if e := corbeille(l); e != nil {
			t.dire(e.Error())
			return 8
		}
	}
	delete(n, b.Id)
	ecrireNotes(ficheBonus(jeu), n)
	t.dire(tr("bonusRetire"))
	return 0
}
