//go:build !windows

package main

// Pour les essais seulement : le même launcher, dans un navigateur.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var fait []string // ce qui aurait été ouvert

func cacher(*exec.Cmd) {}
func powershell() string {
	if p := os.Getenv("VB_PWSH"); p != "" {
		return p
	}
	return "pwsh"
}
func ouvrir(p string)            { fait = append(fait, "ouvrir "+p); fmt.Println("OUVRIR", p) }
func lancerExe(p string) error   { ouvrir(p); return nil }
func montrer(f string)           { fmt.Println("MONTRER", f) }
func blocNotes(f string)         { fmt.Println("BLOC-NOTES", f) }
func disques() []string          { return nil }
func langueWindows(_ ...string) string      { return strings.TrimSpace(os.Getenv("VB_LANG") + "fr")[:2] }
func versionWindows() string     { return "Windows 11 (essai)" }
func jeuOuvert() bool            { return os.Getenv("VB_OUVERT") == "1" }
func choisirDossier(string) string { return os.Getenv("VB_CHOISI") }
func seul() bool                 { return true }
func dossiersPerso() []string {
	h, _ := os.UserHomeDir()
	return []string{filepath.Join(h, "Desktop"), filepath.Join(h, "Documents")}
}
func fenetre(adresse string) {
	fmt.Println(adresse)
	os.WriteFile(filepath.Join(os.TempDir(), "adresse.txt"), []byte(adresse), 0o644)
	select {}
}
func barreTitre(bool) {}

// Pour les essais : la « corbeille » est un dossier à côté.
func corbeille(l []string) error {
	for _, f := range l {
		d := filepath.Join(filepath.Dir(f), ".corbeille")
		os.MkdirAll(d, 0o755)
		if e := os.Rename(f, filepath.Join(d, filepath.Base(f))); e != nil {
			return e
		}
	}
	fait = append(fait, "corbeille")
	return nil
}
