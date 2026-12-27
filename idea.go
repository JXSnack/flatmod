package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flatmod/flatmod/gradle"
	"github.com/flatmod/flatmod/idea"
)

var IdeaCommand = flag.NewFlagSet("idea", flag.ExitOnError)

func Idea() {
	if _, err := os.Stat(".idea"); err != nil {
		fmt.Fprintf(os.Stderr, "idea: no .idea directory found")
		os.Exit(1)
	}

	// command
	path := PathFlag(IdeaCommand)
	IdeaCommand.Parse(os.Args[1:])

	file, cfg := GetMod(*path)
	if file == nil {
		os.Exit(1)
	}

	// make workspace
	workspace, err := gradle.NewWorkspace(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	err = workspace.Generate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	// download local dependencies
	err = workspace.DownloadLocalDeps()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	// get minecraft & jars
	classpath, err := workspace.GetClasspath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	// make XML
	os.MkdirAll(filepath.Join(".idea", "libraries"), 0700)

	name := filepath.Base(strings.TrimSuffix(file.Path, ".fmod"))
	mc := idea.MakeMinecraft(name, classpath.Minecraft, classpath.MinecraftLibraries)
	mc.Indent(4)
	err = mc.WriteToFile(filepath.Join(".idea", "libraries", fmt.Sprintf("%s-minecraft.xml", name)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	libs := idea.MakeDependencies(name, classpath.Dependencies)
	libs.Indent(4)
	err = libs.WriteToFile(filepath.Join(".idea", "libraries", fmt.Sprintf("%s-dependencies.xml", name)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	// make IML
	doc := idea.MakeIML(name, cfg.FacetPlatform, file.Group)
	doc.Indent(2)
	err = doc.WriteToFile(filepath.Join(".idea", "flatmod-project.iml"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}
}
