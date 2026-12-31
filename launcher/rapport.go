package main

// Le rapport de bug : le même que « BUG - RAPPORT - REPORT.bat », sans le nom de l'utilisateur Windows.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func nombreTexte(n int) string { return strconv.Itoa(n) }

type Bug struct {
	Sujet string `json:"sujet"`
	Quoi  string `json:"quoi"`
	Avant string `json:"avant"`
}

func faireRapport(jeu string, b Bug) string {
	var r strings.Builder
	l := func(f string, a ...any) { fmt.Fprintf(&r, f+"\r\n", a...) }
	titre := func(s string) { l("\r\n===== %s =====", s) }
	fichier := func(nom string, max int) {
		titre(nom)
		p := filepath.Join(jeu, nom)
		if !existe(p) {
			l("(absent / missing)")
			return
		}
		x := strings.Split(strings.ReplaceAll(lire(p), "\r", ""), "\n")
		if len(x) > max {
			l("(... %d lignes avant / lines before)", len(x)-max)
			x = x[len(x)-max:]
		}
		for _, s := range x {
			l("%s", s)
		}
	}
	d := decrire(jeu)
	l("BUNDLE VICE - RAPPORT DE BUG / BUG REPORT")
	l("%s", time.Now().Format("2006-01-02 15:04"))
	l("Launcher : %s, %s", Version, runtime.GOOS)
	l("Windows : %s", versionWindows())
	l("Jeu / Game : %s, %s", d.Nom, jeu)
	l("VISE : %s", d.Vise)
	l("Kerosene : %v", existe(filepath.Join(jeu, "plugins", "Kerosene.asi")))
	switch {
	case reCoupe.MatchString(lire(filepath.Join(jeu, "vise.ini"))):
		l("Scripts : COUPES dans vise.ini / TURNED OFF in vise.ini (enable_luau_watch = false)")
	case !existe(luauAsi(jeu)):
		l("Scripts : vise-luau.asi absent / missing")
	default:
		l("Scripts : ok")
	}
	if b.Quoi != "" {
		titre("Le joueur / The player")
		l("%s", b.Sujet)
		l("%s", b.Quoi)
		l("%s", b.Avant)
	}
	f := fiche(jeu)
	manque := []string{}
	for _, n := range f {
		if !existe(sous(jeu, n)) {
			manque = append(manque, n)
		}
	}
	if len(f) == 0 {
		l("Bundle : pas installe / not installed")
	} else {
		l("Bundle : %s %s, %d fichiers / files, %d absents / missing", d.Version, d.Langue, len(f), len(manque))
		for i, n := range manque {
			if i < 30 {
				l("  - %s", n)
			}
		}
	}
	for _, n := range []string{"plugins", "mods", "scripts"} {
		titre(n)
		x, _ := os.ReadDir(filepath.Join(jeu, n))
		for _, e := range x {
			if e.IsDir() {
				l("%s\\", e.Name())
			} else if i, err := e.Info(); err == nil {
				l("%s  %d", e.Name(), i.Size())
			}
		}
	}
	if d.Nom == "Coroq" {
		titre("Coroq")
		for _, m := range regexp.MustCompile(`"(?:scriptHooks|scriptHooksOff|mods)"\s*:\s*\[[^\]]*\]`).FindAllString(lire(coroqReglages()), -1) {
			l("%s", m)
		}
		fichier("vise-coroq.log", 50)
	}
	if d.Nom == "Darner" { // son dernier journal : ce qu'il dit des mods, des touches, et la fin
		titre("Darner")
		j, _ := filepath.Glob(filepath.Join(os.Getenv("LOCALAPPDATA"), "darner", "logs", "darner-play-*native*.log"))
		var der string
		var quand time.Time
		for _, f := range j {
			if i, e := os.Stat(f); e == nil && !strings.Contains(filepath.Base(f), "pipelines") && i.ModTime().After(quand) {
				der, quand = f, i.ModTime()
			}
		}
		if der != "" {
			l("%s", filepath.Base(der))
			court := func(x string) string {
				if len(x) > 600 {
					x = x[:600]
				}
				return strings.TrimRight(x, "\r")
			}
			t := strings.Split(strings.TrimRight(lire(der), "\r\n"), "\n")
			re, n := regexp.MustCompile(`this version|mods|darner_input|strangers| WARN | ERROR |panic|fault|removed`), 0
			for _, x := range t {
				if n < 150 && re.MatchString(x) {
					n++
					l("%s", court(x))
				}
			}
			l("(...)")
			for _, x := range t[max(0, len(t)-25):] {
				l("%s", court(x))
			}
		}
	}
	fichier("vise.ini", 200)
	fichier("vise.log", 6000)
	return anonyme(r.String())
}
func anonyme(t string) string {
	noms := []string{os.Getenv("USERNAME"), filepath.Base(os.Getenv("USERPROFILE"))}
	if u, e := user.Current(); e == nil {
		noms = append(noms, u.Username[strings.LastIndex(u.Username, `\`)+1:])
	}
	for _, n := range noms {
		if len(n) > 1 {
			t = regexp.MustCompile(`(?i)(\\Users\\|\\\\Users\\\\|/home/)`+regexp.QuoteMeta(n)+`([\\/\s'"]|$)`).ReplaceAllString(t, "${1}...${2}")
		}
	}
	return t
}

// Le relais reçoit le rapport et ouvre le bug sur GitHub. Son adresse est dans le bundle : outils\relais.txt.
func relais() string {
	u := strings.TrimSpace(lire(filepath.Join(dossierBundle(), "outils", "relais.txt")))
	if os.Getenv("VB_RELAIS") != "" {
		return os.Getenv("VB_RELAIS")
	}
	if strings.HasPrefix(u, "https://") {
		return u
	}
	return ""
}

type Envoi struct {
	Mode   string `json:"mode"` // direct ou page
	Numero int    `json:"numero"`
	Url    string `json:"url"`
	Fich   string `json:"fichier"`
}

func titreBug(b Bug) string {
	q := []rune(strings.TrimSpace(strings.Split(b.Quoi, "\n")[0]))
	if len(q) > 70 {
		q = append(q[:69], '…')
	}
	return "[" + b.Sujet + "] " + string(q)
}
func envoyerBug(jeu string, b Bug) Envoi {
	texte := faireRapport(jeu, b)
	f := filepath.Join(donnees(), "rapport-bug.txt")
	os.WriteFile(f, []byte("\ufeff"+texte), 0o644)
	r := Envoi{Mode: "page", Fich: f}
	if u := relais(); u != "" {
		c, _ := json.Marshal(map[string]string{"titre": titreBug(b), "sujet": b.Sujet, "quoi": b.Quoi, "avant": b.Avant, "version": versionInstallee(jeu), "langue": regl.Langue, "rapport": fin(texte, 55000)})
		if x, e := (&http.Client{Timeout: 25 * time.Second}).Post(u, "application/json", bytes.NewReader(c)); e == nil {
			var p struct {
				Numero int    `json:"numero"`
				Url    string `json:"url"`
			}
			e = json.NewDecoder(io.LimitReader(x.Body, 1<<16)).Decode(&p)
			x.Body.Close()
			if e == nil && x.StatusCode == 200 && p.Numero > 0 {
				r.Mode, r.Numero, r.Url = "direct", p.Numero, github()+"/"+Depot+"/issues/"+strconv.Itoa(p.Numero)
			}
		}
	}
	if r.Mode == "page" { // en secours : la page GitHub, déjà remplie ; le joueur y glisse le fichier
		d := decrire(jeu)
		corps := fmt.Sprintf("%s\n\n%s\n\n- Bundle %s, %s, VISE %s\n- %s\n\n%s\n", b.Quoi, b.Avant, d.Version, d.Nom, d.Vise, versionWindows(), tr("glisse"))
		r.Url = github() + "/" + Depot + "/issues/new?title=" + url.QueryEscape(titreBug(b)) + "&body=" + url.QueryEscape(corps)
		ouvrir(r.Url)
		montrer(f)
	}
	regl.Rapports = append([]Rapport{{Numero: r.Numero, Titre: titreBug(b), Date: time.Now().Format("2006-01-02"), Etat: map[bool]string{true: "recu", false: "page"}[r.Mode == "direct"], Url: r.Url}}, regl.Rapports...)
	if len(regl.Rapports) > 12 {
		regl.Rapports = regl.Rapports[:12]
	}
	garderReglages()
	return r
}

// La fin d'un texte : les dernières lignes du journal sont les plus utiles.
func fin(t string, n int) string {
	if len(t) <= n {
		return t
	}
	return t[:2500] + "\r\n(...)\r\n" + strings.ToValidUTF8(t[len(t)-n+2500:], "")
}

// Où en sont les bugs déjà envoyés ?
func suivreRapports() {
	for i := range regl.Rapports {
		p := &regl.Rapports[i]
		if p.Numero == 0 || p.Etat == "corrige" || os.Getenv("VB_GITHUB") != "" {
			continue
		}
		r, e := demander("https://api.github.com/repos/" + Depot + "/issues/" + strconv.Itoa(p.Numero))
		if e != nil {
			return
		}
		var x struct {
			State string `json:"state"`
			Why   string `json:"state_reason"`
		}
		json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&x)
		r.Body.Close()
		if x.State == "closed" {
			p.Etat = map[bool]string{true: "ferme", false: "corrige"}[x.Why == "not_planned"]
		}
	}
	garderReglages()
}
