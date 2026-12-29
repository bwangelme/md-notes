package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: resources <windows-build-dir> <output.syso>")
		os.Exit(2)
	}
	if err := writeResources(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writeResources(dir, output string) error {
	iconFile, err := os.Open(filepath.Join(dir, "icon.ico"))
	if err != nil {
		return err
	}
	defer iconFile.Close()
	icon, err := winres.LoadICO(iconFile)
	if err != nil {
		return err
	}

	manifestXML, err := os.ReadFile(filepath.Join(dir, "wails.exe.manifest"))
	if err != nil {
		return err
	}
	manifest, err := winres.AppManifestFromXML(manifestXML)
	if err != nil {
		return err
	}

	versionJSON, err := os.ReadFile(filepath.Join(dir, "info.json"))
	if err != nil {
		return err
	}
	var metadata version.Info
	if err := metadata.UnmarshalJSON(versionJSON); err != nil {
		return err
	}

	var resources winres.ResourceSet
	if err := resources.SetIcon(winres.RT_ICON, icon); err != nil {
		return err
	}
	resources.SetManifest(manifest)
	resources.SetVersionInfo(metadata)

	file, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := resources.WriteObject(file, winres.ArchAMD64); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
