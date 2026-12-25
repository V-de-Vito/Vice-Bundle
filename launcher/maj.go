package main

// Les versions en ligne : la dernière, le téléchargement, et le retour à une version d'avant.

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var web = &http.Client{Timeout: 15 * time.Second}

func demander(u string) (*http.Response, error) {
	q, e := http.NewRequest("GET", u, nil)
	if e != nil {
		return nil, e
	}
	q.Header.Set("User-Agent", "Bundle-Vice-Launcher")
	return web.Do(q)
}

var reTag = regexp.MustCompile(`/tag/(v?(\d+\.\d+(\.\d+)?))$`)

// L'adresse « releases/latest » renvoie vers la dernière version : son adresse finit par son numéro.
func derniereVersion() (tag, num string) {
	c := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	q, _ := http.NewRequest("GET", github()+"/"+Depot+"/releases/latest", nil)
	q.Header.Set("User-Agent", "Bundle-Vice-Launcher")
	r, e := c.Do(q)
	if e != nil {
		return "", ""
	}
	r.Body.Close()
	if m := reTag.FindStringSubmatch(r.Header.Get("Location")); m != nil {
		return m[1], m[2]
	}
	return "", ""
}

// Télécharge une version et l'extrait dans `vers`, qui n'est remplacé que si tout est là.
func telecharger(t *Tache, tag, vers string, de, a int) error {
	q, _ := http.NewRequest("GET", github()+"/"+Depot+"/releases/download/"+tag+"/Bundle-Vice.zip", nil)
	q.Header.Set("User-Agent", "Bundle-Vice-Launcher")
	r, e := (&http.Client{Timeout: 30 * time.Minute}).Do(q)
	if e != nil {
		return errors.New(tr("sansInternet"))
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s (%d)", tr("telechargementRate"), r.StatusCode)
	}
	temp := vers + ".temp"
	os.RemoveAll(temp)
	if e = os.MkdirAll(temp, 0o755); e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	f := filepath.Join(temp, "colis.zip")
	w, e := os.Create(f)
	if e != nil {
		return e
	}
	var lu int64
	b := make([]byte, 1<<17)
	for {
		n, e := r.Body.Read(b)
		if n > 0 {
			if _, x := w.Write(b[:n]); x != nil {
				w.Close()
				return x
			}
			lu += int64(n)
			if r.ContentLength > 0 {
				t.avance(1, de+int(lu*int64(a-de)*8/10/r.ContentLength))
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			w.Close()
			return errors.New(tr("sansInternet"))
		}
	}
	w.Close()
	x := filepath.Join(temp, "x")
	if e = extraire(f, x); e != nil {
		return e
	}
	if !complet(x) {
		if s := sousDossiers(x); len(s) == 1 && complet(s[0]) {
			x = s[0]
		} else {
			return errors.New(tr("telechargementRate"))
		}
	}
	t.avance(1, a)
	garde := vers + ".avant"
	os.RemoveAll(garde)
	if existe(vers) {
		if e = os.Rename(vers, garde); e != nil {
			return e
		}
	}
	if e = os.Rename(x, vers); e != nil {
		os.Rename(garde, vers)
		return e
	}
	os.RemoveAll(garde)
	return nil
}
func extraire(f, vers string) error {
	z, e := zip.OpenReader(f)
	if e != nil {
		return errors.New(tr("telechargementRate"))
	}
	defer z.Close()
	for _, x := range z.File {
		n := strings.ReplaceAll(x.Name, `\`, "/")
		p := filepath.Join(vers, filepath.FromSlash(n))
		if !strings.HasPrefix(p, filepath.Clean(vers)+string(os.PathSeparator)) {
			return errors.New(tr("telechargementRate"))
		}
		if strings.HasSuffix(n, "/") {
			os.MkdirAll(p, 0o755)
			continue
		}
		if e = os.MkdirAll(filepath.Dir(p), 0o755); e != nil {
			return e
		}
		a, e := x.Open()
		if e != nil {
			return e
		}
		b, e := os.Create(p)
		if e != nil {
			a.Close()
			return e
		}
		_, e = io.Copy(b, a)
		a.Close()
		if y := b.Close(); e == nil {
			e = y
		}
		if e != nil {
			return e
		}
	}
	return nil
}

// La version publiée juste avant `num`.
func versionAvant(num string) (tag, avant string) {
	api := "https://api.github.com"
	if os.Getenv("VB_GITHUB") != "" {
		api = github() + "/api"
	}
	r, e := demander(api + "/repos/" + Depot + "/releases?per_page=20")
	if e != nil {
		return "", ""
	}
	defer r.Body.Close()
	var l []struct {
		Tag string `json:"tag_name"`
		B   bool   `json:"draft"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&l) != nil {
		return "", ""
	}
	for _, x := range l {
		v := strings.TrimPrefix(x.Tag, "v")
		if !x.B && reVersion.FindString(v) == v && plusRecente(num, v) && plusRecente(v, avant) {
			tag, avant = x.Tag, v
		}
	}
	return tag, avant
}
