//go:build !windows

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipDe(fichiers map[string]string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, c := range fichiers {
		w, _ := z.Create(n)
		w.Write([]byte(c))
	}
	z.Close()
	return b.Bytes()
}

func TestBonus(t *testing.T) {
	r := t.TempDir()
	t.Setenv("LOCALAPPDATA", filepath.Join(r, "app"))
	textes = map[string]map[string]string{}
	version := "1.4.1"
	deja := map[string][]byte{}
	armes := func() []byte {
		if deja[version] == nil {
			deja[version] = zipDe(map[string]string{"plugins/special-weapons-buyable.asi": "asi " + version, "plugins/special-weapons-buyable.ini": "ini neuf", "README.md": "x"})
		}
		return deja[version]
	}
	gore := zipDe(map[string]string{"mods/EnhancedGore.asi": "gore", "mods/EnhancedGore-update.cmd": "cmd", "README.txt": "x"})
	habits := zipDe(map[string]string{"Install.bat": "@echo", "Uninstall.bat": "@echo", "mods/WardrobeStudio.asi": "x"})
	faux := false
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		p := q.URL.Path
		if strings.HasPrefix(p, "/api/repos/") {
			var nom string
			var c []byte
			switch {
			case strings.Contains(p, "special-weapons"):
				nom, c = "Special-Weapons-Buyable-"+version+".zip", armes()
			case strings.Contains(p, "enhanced-gore"):
				nom, c = "EnhancedGore-1.5.1.zip", gore
			case strings.Contains(p, "outfitters"):
				nom, c = "leonida-outfitters-2.2.0.zip", habits
			default:
				w.WriteHeader(404)
				return
			}
			h := sha256.Sum256(c)
			d := "sha256:" + hex.EncodeToString(h[:])
			if faux {
				d = "sha256:00"
			}
			json.NewEncoder(w).Encode(map[string]any{"tag_name": "v" + strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(nom, "Special-Weapons-Buyable-"), "EnhancedGore-"), "leonida-outfitters-"), ".zip"),
				"assets": []map[string]any{{"name": "autre.zip", "browser_download_url": s.URL + "/non", "size": 3}, {"name": nom, "browser_download_url": s.URL + "/dl/" + nom, "size": len(c), "digest": d}}})
			return
		}
		switch {
		case strings.Contains(p, "Special"):
			w.Write(armes())
		case strings.Contains(p, "Gore"):
			w.Write(gore)
		case strings.Contains(p, "leonida"):
			w.Write(habits)
		default:
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	t.Setenv("VB_GITHUB", s.URL)
	jeu := filepath.Join(r, "jeu")
	os.MkdirAll(filepath.Join(jeu, "plugins"), 0o755)
	tache := &Tache{}
	autre := filepath.Join(r, "autre")
	L := []Jeu{{Dossier: jeu}, {Dossier: autre}}

	// sans VISE : refusé
	if c := faireBonus(tache, jeu, "armes"); c != 9 {
		t.Fatal("sans VISE", c)
	}
	os.WriteFile(filepath.Join(jeu, "vise_core.dll"), []byte("x"), 0o644)
	if c := faireBonus(tache, jeu, "armes"); c != 0 {
		t.Fatal("armes", c, tache.Journal)
	}
	if lire(filepath.Join(jeu, "plugins", "special-weapons-buyable.asi")) != "asi 1.4.1" || existe(filepath.Join(jeu, "plugins", "README.md")) {
		t.Fatal("fichiers")
	}
	e := etatsBonus(L)
	if e[0].Installe[jeu] != "1.4.1" || e[0].Enligne != "1.4.1" {
		t.Fatalf("%+v", e[0])
	}
	// mise à jour : le .ini du joueur reste
	os.WriteFile(filepath.Join(jeu, "plugins", "special-weapons-buyable.ini"), []byte("mes reglages"), 0o644)
	version = "1.5.0"
	lu = lu.AddDate(-1, 0, 0)
	if c := faireBonus(tache, jeu, "armes"); c != 0 {
		t.Fatal("maj", c, tache.Journal)
	}
	if lire(filepath.Join(jeu, "plugins", "special-weapons-buyable.ini")) != "mes reglages" || lire(filepath.Join(jeu, "plugins", "special-weapons-buyable.asi")) != "asi 1.5.0" {
		t.Fatal("maj fichiers")
	}
	if etatsBonus(L)[0].Installe[jeu] != "1.5.0" {
		t.Fatal("maj version")
	}
	// Enhanced Gore : son .asi va dans plugins, pas son outil de mise à jour
	if c := faireBonus(tache, jeu, "gore"); c != 0 || lire(filepath.Join(jeu, "plugins", "EnhancedGore.asi")) != "gore" || existe(filepath.Join(jeu, "plugins", "EnhancedGore-update.cmd")) {
		t.Fatal("gore", c)
	}
	// retirer : à la corbeille, l'autre reste
	if c := retirerBonus(tache, jeu, "armes"); c != 0 || existe(filepath.Join(jeu, "plugins", "special-weapons-buyable.asi")) || !existe(filepath.Join(jeu, "plugins", ".corbeille", "special-weapons-buyable.ini")) || !existe(filepath.Join(jeu, "plugins", "EnhancedGore.asi")) {
		t.Fatal("retirer", c)
	}
	if etatsBonus(L)[0].Installe[jeu] != "" || etatsBonus(L)[3].Installe[jeu] != "1.5.1" {
		t.Fatal("etat apres retrait")
	}
	// effacé à la main : plus installé
	os.Remove(filepath.Join(jeu, "plugins", "EnhancedGore.asi"))
	if etatsBonus(L)[3].Installe[jeu] != "" {
		t.Fatal("efface a la main")
	}
	// un installateur à lui : extrait, puis ouvert
	fait = nil
	if c := faireBonus(tache, autre, "outfitters"); c != 0 || len(fait) == 0 || !strings.HasSuffix(fait[len(fait)-1], "Install.bat") {
		t.Fatal("outfitters", c, fait)
	}
	if x := etatsBonus(L)[2]; x.Installe[autre] != "2.2.0" || x.Installe[jeu] != "" {
		t.Fatalf("%+v", x)
	}
	if c := retirerBonus(tache, autre, "outfitters"); c != 0 || !strings.HasSuffix(fait[len(fait)-1], "Uninstall.bat") {
		t.Fatal("desinstallateur", fait)
	}
	// une empreinte fausse : rien n'est posé
	faux = true
	lu = lu.AddDate(-1, 0, 0)
	if c := faireBonus(tache, jeu, "gore"); c == 0 || existe(filepath.Join(jeu, "plugins", "EnhancedGore.asi")) {
		t.Fatal("empreinte", c)
	}
}
