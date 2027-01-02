package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/flatmod/flatmod/gradle"
)

var BuildCommand = flag.NewFlagSet("build", flag.ExitOnError)

func Build() {
	path := PathFlag(BuildCommand)
	reuseGenerated := ReuseGenerated(BuildCommand)
	out := BuildCommand.String("o", "", "output name for jar")
	BuildCommand.Parse(os.Args[1:])

	file, _ := GetMod(*path)
	if file == nil {
		os.Exit(1)
	}

	// lint
	Lint(file)

	// make workspace
	workspace, err := gradle.NewWorkspace(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	if !*reuseGenerated {
		err = workspace.Generate()
		if err != nil {
			fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
			os.Exit(1)
		}
	} else {
		if _, err := os.Stat(workspace.Dir()); err != nil {
			fmt.Fprintf(os.Stderr, "flatmod: there is no workspace at %q to reuse\n", workspace.Dir())
			os.Exit(1)
		}
	}

	// download local dependencies
	err = workspace.DownloadLocalDeps()
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}

	// execute build
	args := []string{"build", "--quiet"}
	if *out != "" {
		args = append(args, fmt.Sprintf("-PjarName=%s", *out))
	}

	err = workspace.ExecGradlew(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v\n", err)
		os.Exit(1)
	}
}
