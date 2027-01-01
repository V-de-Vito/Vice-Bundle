package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLmb(t *testing.T) {
	r := t.TempDir()
	m := func(p string) { p = filepath.Join(r, p); os.MkdirAll(filepath.Dir(p), 0o755); os.WriteFile(p, []byte("x"), 0o644) }
	v := func(p, attendu, nom string) {
		d := dossierJeu(filepath.Join(r, p))
		if attendu == "" && d == "" { return }
		if d != filepath.Join(r, attendu) || nomJeu(d) != nom { t.Errorf("%s : %s %s", p, d, nomJeu(d)) }
	}
	m("n/larp.exe"); m("n/larp-launcher.exe"); m("n/tools/larp_runtime.dll"); m("n/tools/larp-convert.exe"); m("n/bin/larp.exe")
	v("n", "n", "Larp More Better"); v("n/bin", "n", "Larp More Better"); v("n/tools", "n", "Larp More Better"); v("n/larp.exe", "n", "Larp More Better")
	m("p/larp-launcher.exe"); m("p/tools/larp_runtime.dll"); m("p/bin/larp.exe"); v("p", "", ""); v("p/bin", "", "")
	m("a/larp-launcher.exe"); m("a/bin/larp.exe"); v("a", "a/bin", "Larp More Better"); v("a/bin", "a/bin", "Larp More Better")
	m("l/larp.exe"); v("l", "l", "LARP")
	m("t/tequila.exe"); m("t/native/tequila-native.exe"); v("t", "t", "Tequila"); m("v/vodka.exe"); v("v", "v", "VODKA")
}

func TestDarner(t *testing.T) {
	r := t.TempDir()
	m := func(p, c string) { p = filepath.Join(r, p); os.MkdirAll(filepath.Dir(p), 0o755); os.WriteFile(p, []byte(c), 0o644) }
	v := func(p, attendu, nom string) {
		d := dossierJeu(filepath.Join(r, p))
		if attendu == "" && d == "" { return }
		if d != filepath.Join(r, attendu) || nomJeu(d) != nom { t.Errorf("%s : %s %s", p, d, nomJeu(d)) }
	}
	for _, x := range []string{"d/darner.exe", "d/native/darner.exe", "d/native/darner_native.dll"} { m(x, "x") }
	for _, x := range []string{"d", "d/darner.exe", "d/native", "d/native/darner.exe"} { v(x, "d/native", "Darner") }
	if e := exeLanceur(filepath.Join(r, "d/native")); e != filepath.Join(r, "d/darner.exe") { t.Error(e) }
	m("neuf/darner.exe", "x"); v("neuf", "", "")
	m("d2/larp.exe", "x"); m("d2/larp-launcher.exe", "x"); m("d2/tools/larp_runtime.dll", "x"); m("d2/darner.exe", "x"); m("d2/native/darner.exe", "x"); m("d2/native/darner_native.dll", "x")
	v("d2", "d2", "Larp More Better"); v("d2/darner.exe", "d2/native", "Darner"); v("d2/native", "d2/native", "Darner")
	m("t/tequila.exe", "x"); m("t/native/darner_native.dll", "x"); v("t", "t", "Tequila")
	t.Setenv("LOCALAPPDATA", filepath.Join(r, "app")); t.Setenv("USERNAME", "quent")
	m("app/darner/logs/darner-play-20261227-205859-23512.log", "cpu            AMD\r\nnative         V:\\Games\\Grand Theft Auto VI\\game\\native\\darner.exe\r\n")
	m("app/darner/logs/darner-play-20261227-204259-19508.log", "native         wrote darner_native.dll, darner-native.exe to C:\\Users\\<user>\\X\\native\nnative         made render.pipelines: 104248 pipelines\n")
	m("app/darner/logs/darner-play-20261227-205859-23512-native.log", "native         Z:\\non\\native\\darner.exe\n")
	j := journauxDarner()
	if len(j) != 2 || j[0] != `V:\Games\Grand Theft Auto VI\game\native` || j[1] != `C:\Users\quent\X\native` { t.Errorf("%q", j) }
}

func TestSuspectMandy(t *testing.T) {
	r := t.TempDir()
	m := func(p string) { p = filepath.Join(r, p); os.MkdirAll(filepath.Dir(p), 0o755); os.WriteFile(p, []byte("x"), 0o644) }
	v := func(p, attendu, nom string) {
		d := dossierJeu(filepath.Join(r, p))
		if attendu == "" && d == "" { return }
		if d != filepath.Join(r, attendu) || nomJeu(d) != nom { t.Errorf("%s : %s %s", p, d, nomJeu(d)) }
	}
	for _, x := range []string{"S/native/suspect-native.exe", "S/native/native/suspect-native.exe", "S/native/native/suspect_native.dll"} { m(x) }
	for _, x := range []string{"S/native", "S/native/suspect-native.exe", "S/native/native", "S"} { v(x, "S/native/native", "Suspect") }
	m("S2/native/suspect-native.exe"); v("S2/native", "", "")
	m("M/leonida.exe"); m("M/Mandy.exe"); v("M", "M", "Mandy"); v("M/leonida.exe", "M", "Mandy"); m("M/native/leonida-native.exe"); v("M/native", "M", "Mandy"); v("M/native/leonida-native.exe", "M", "Mandy")
	t.Setenv("APPDATA", filepath.Join(r, "ad"))
	os.MkdirAll(filepath.Join(r, "ad", "app.mandy.launcher"), 0o755)
	os.WriteFile(filepath.Join(r, "ad", "app.mandy.launcher", "launcher-config.json"), []byte(`{"paths":{"leonidaExe":"C:\\Mandy\\leonida.exe"},"installDir":"C:\\Mandy"}`), 0o644)
	if d := dossierMandy(); d != `C:\Mandy\leonida.exe` { t.Error(d) }
}
