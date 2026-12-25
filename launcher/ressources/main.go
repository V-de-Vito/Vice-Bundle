// Fabrique ../rsrc_windows_amd64.syso : l'icône, le nom et la version du launcher.
package main

import (
	"image/png"
	"os"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func main() {
	f, e := os.Open("icone.png")
	if e != nil {
		panic(e)
	}
	im, e := png.Decode(f)
	if e != nil {
		panic(e)
	}
	ic, e := winres.NewIconFromResizedImage(im, []int{256, 128, 64, 48, 32, 24, 16})
	if e != nil {
		panic(e)
	}
	rs := winres.ResourceSet{}
	rs.SetIcon(winres.ID(1), ic)
	rs.SetManifest(winres.AppManifest{Identity: winres.AssemblyIdentity{Name: "BundleVice.Launcher", Version: [4]uint16{1, 0, 0, 0}}, Description: "Bundle Vice Launcher", Compatibility: winres.Win10AndAbove, ExecutionLevel: winres.AsInvoker, DPIAwareness: winres.DPIPerMonitorV2, UseCommonControlsV6: true, LongPathAware: true})
	v := version.Info{FileVersion: [4]uint16{1, 0, 0, 0}, ProductVersion: [4]uint16{1, 0, 0, 0}}
	for k, s := range map[string]string{version.ProductName: "Bundle Vice", version.FileDescription: "Bundle Vice Launcher", version.CompanyName: "Vito98", version.LegalCopyright: "Vito98, licence MIT", version.OriginalFilename: "Bundle Vice Launcher.exe", version.FileVersion: "1.0.0", version.ProductVersion: "1.0.0"} {
		v.Set(version.LangDefault, k, s)
	}
	rs.SetVersionInfo(v)
	o, e := os.Create("../rsrc_windows_amd64.syso")
	if e != nil {
		panic(e)
	}
	if e = rs.WriteObject(o, winres.ArchAMD64); e != nil {
		panic(e)
	}
	o.Close()
}
