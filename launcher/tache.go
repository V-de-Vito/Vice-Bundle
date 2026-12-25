package main

// Une seule tâche longue à la fois ; l'interface lit son avancement.

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Tache struct {
	Quoi    string   `json:"quoi"` // installer, retirer, telecharger...
	Pct     int      `json:"pct"`
	Etape   int      `json:"etape"` // 0 jeu, 1 bundle, 2 VISE, 3 fichiers, 4 fini
	Journal []string `json:"journal"`
	Finie   bool     `json:"finie"`
	Code    int      `json:"code"` // 0 : réussi
	Message string   `json:"message"`
}

var tache *Tache

func lancerTache(quoi string, f func(t *Tache) int) bool {
	verrou.Lock()
	defer verrou.Unlock()
	if tache != nil && !tache.Finie {
		return false
	}
	t := &Tache{Quoi: quoi, Journal: []string{}}
	tache = t
	go func() {
		code := func() (c int) {
			defer func() {
				if e := recover(); e != nil {
					t.dire("Erreur interne")
					c = 99
				}
			}()
			return f(t)
		}()
		verrou.Lock()
		t.Code, t.Finie = code, true
		if code == 0 {
			t.Pct, t.Etape = 100, 4
		}
		verrou.Unlock()
	}()
	return true
}
func (t *Tache) dire(s string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return
	}
	verrou.Lock()
	t.Journal = append(t.Journal, s)
	t.Message = s
	verrou.Unlock()
}
func (t *Tache) avance(etape, pct int) {
	verrou.Lock()
	if pct > t.Pct {
		t.Pct = pct
	}
	t.Etape = etape
	verrou.Unlock()
}

const debutPS = "#PARTIE-" + "POWERSHELL"

var reEtape = regexp.MustCompile(`^\s*\[(\d)/4\]`)

// Fait tourner l'installateur du bundle, sans question et sans fenêtre.
func installateur(t *Tache, ici, jeu, choix string, plus ...string) int {
	commande := `$OutputEncoding=[Console]::OutputEncoding=New-Object Text.UTF8Encoding($false); $t=[IO.File]::ReadAllText($env:VB_FICHIER); $m='#PARTIE-'+'POWERSHELL'; & ([scriptblock]::Create($t.Substring($t.IndexOf($m)))); exit $LASTEXITCODE`
	c := exec.Command(powershell(), "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", commande)
	k, p := "1", "1"
	if !regl.Kerosene {
		k = "0"
	}
	if !regl.Photos {
		p = "0"
	}
	env := []string{}
	for _, e := range os.Environ() {
		if u := strings.ToUpper(e); !strings.HasPrefix(u, "VB_") && !strings.HasPrefix(u, "PSMODULEPATH=") {
			env = append(env, e)
		}
	}
	c.Env = append(env, "VB_ICI="+ici, "VB_FICHIER="+filepath.Join(ici, Bat), "VB_JEU="+jeu, "VB_CHOIX="+choix, "VB_LANGUE="+regl.LangueMod, "VB_MUET=1", "VB_KEROSENE="+k, "VB_PHOTOS="+p)
	if g := os.Getenv("VB_GITHUB"); g != "" {
		c.Env = append(c.Env, "VB_GITHUB="+g)
	}
	c.Env = append(c.Env, plus...)
	c.Dir = ici
	cacher(c)
	sortie, e := c.StdoutPipe()
	if e != nil {
		t.dire(e.Error())
		return 98
	}
	c.Stderr = c.Stdout
	if e = c.Start(); e != nil {
		t.dire(e.Error())
		return 98
	}
	fini := make(chan bool)
	go func() { // entre deux étapes, la barre avance doucement vers la suivante
		buts := []int{10, 28, 58, 96, 100}
		for {
			select {
			case <-fini:
				return
			case <-time.After(700 * time.Millisecond):
				verrou.Lock()
				if b := buts[min(t.Etape, 4)]; t.Pct < b {
					t.Pct++
				}
				verrou.Unlock()
			}
		}
	}()
	l := bufio.NewScanner(sortie)
	l.Buffer(make([]byte, 0, 65536), 1<<20)
	credits := false
	for l.Scan() {
		s := l.Text()
		if m := reEtape.FindStringSubmatch(s); m != nil {
			n := nombre(m[1])
			credits = false
			t.avance(n, []int{0, 12, 30, 60, 98}[n])
		}
		if credits || strings.HasPrefix(strings.TrimSpace(s), "BUNDLE VICE -") {
			credits = true
			continue
		}
		t.dire(s)
	}
	e = c.Wait()
	close(fini)
	if e != nil {
		if x, ok := e.(*exec.ExitError); ok {
			return x.ExitCode()
		}
		return 98
	}
	return 0
}
