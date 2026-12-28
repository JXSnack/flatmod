package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/flatmod/flatmod/cyclic"
	"github.com/flatmod/flatmod/lint"
)

// TODO: actual docs

var DocsCommand = flag.NewFlagSet("docs", flag.ExitOnError)

func Docs() {
	path := PathFlag(CheckCommand)
	CheckCommand.Parse(os.Args[1:])

	file, _ := GetMod(*path)
	if file == nil {
		os.Exit(1)
	}

	// diagram
	files, err := lint.FindFiles(file, filepath.Dir(*path))
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: finding files: %v\n", err)
		os.Exit(1)
	}

	os.MkdirAll(filepath.Join(".flatmod", "docs"), 0700)

	packageAccess := lint.GetPackagesFromFiles(files)
	cycles := cyclic.FindCycles(packageAccess)
	err = cyclic.DrawGraph(file.Group, filepath.Join(".flatmod", "docs", "imports.png"), packageAccess, cycles)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: making diagram: %v\n", err)
		os.Exit(1)
	}
}
