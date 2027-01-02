package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/flatmod/flatmod/cache"
	"github.com/flatmod/flatmod/follow"
	"github.com/flatmod/flatmod/helper"
	"github.com/flatmod/flatmod/lint"
	"github.com/flatmod/flatmod/modfile"
	"github.com/flatmod/flatmod/updater"
)

func main() {
	// global flags
	globalFlags := flag.NewFlagSet("fmod", flag.ExitOnError)

	verbose := globalFlags.Bool("v", false, "print more information")
	gitHTTPS := globalFlags.Bool("git-https", false, "use https instead of ssh for git connections")
	noCache := globalFlags.Bool("no-cache", false, "disable cache reading and writing")
	noMemCache := globalFlags.Bool("no-mem-cache", false, "disables memory storage of the cache's filesystem lookups")
	noUpdate := globalFlags.Bool("no-update", false, "disable update checking")
	ignoreCycles := globalFlags.Bool("ignore-cycles", false, "ignore package import cycles")

	// find command beginning
	args := os.Args[1:]

	commandIndex := -1
	for i, arg := range args {
		if len(arg) > 0 && arg[0] != '-' {
			commandIndex = i
			break
		}
	}

	if commandIndex == -1 {
		fmt.Println("fmod is used for managing Flatmod source code.")
		fmt.Println()
		fmt.Println("Usage: fmod [global args] <command> [command args]")
		fmt.Println()
		fmt.Println("All commands:")
		fmt.Println("\tbuild\tbuilds the mod")
		fmt.Println("\tcheck\tlint the code")
		fmt.Println("\tclean\tremove cached files")
		fmt.Println("\tdocs\tcreate a collection of documentation")
		fmt.Println("\tgen\tmanually create the gradle workspace")
		fmt.Println("\tgradle\trun gradle command")
		fmt.Println("\tidea\tupdate IntelliJ configuration")
		fmt.Println("\tinit\tcreate a new project")
		fmt.Println("\tversion\tprint installed version")
		return
	}

	// parse global flags
	if err := globalFlags.Parse(args[:commandIndex]); err != nil {
		os.Exit(1)
	}

	helper.Verbose = *verbose
	helper.ForceGitHTTPS = *gitHTTPS
	helper.CacheEnabled = !*noCache
	helper.MemCacheEnabled = !*noMemCache
	helper.IgnoreCycles = *ignoreCycles

	// check update
	if !*noUpdate {
		updateMsg, err := updater.CheckUpdates()
		if err != nil {
			fmt.Fprintf(os.Stderr, "flatmod: update check failed: %v\n", err)
		}

		if updateMsg != "" {
			fmt.Println(updateMsg)
			fmt.Println()
		}
	}

	// do command
	command := os.Args[commandIndex+1]
	os.Args = append([]string{os.Args[0]}, args[commandIndex+1:]...)

	switch command {
	case "build":
		Build()
	case "check":
		Check()
	case "clean":
		Clean()
	case "docs":
		Docs()
	case "gen":
		Generate()
	case "gradle":
		Gradle()
	case "idea":
		Idea()
	case "init":
		Init()
	case "version":
		Version()
	default:
		fmt.Fprintln(os.Stderr, fmt.Sprintf("%s: unknown command", command))
		os.Exit(1)
	}
}

func GetMod(path string) (*modfile.File, follow.Config) {
	// load .fmod
	file, err := modfile.Find(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return nil, follow.Config{}
	}

	helper.Vprintf("flatmod: using %s\n", file.Path)

	if ok, problems := file.CheckValidity(); !ok {
		fmt.Fprintln(os.Stderr, strings.Join(problems, "\n"))
		return nil, follow.Config{}
	}

	// init cache
	if err := cache.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "%v", err)
		os.Exit(1)
	}

	// load follow
	config, err := follow.GetConfig(file.Follow, file.FollowBranch)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v", err)
		os.Exit(1)
	}

	err = follow.ApplyConfigToFile(config, file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: %v", err)
		os.Exit(1)
	}

	return file, config
}

func PathFlag(set *flag.FlagSet) *string {
	return set.String("p", "", "the path to the flatmod file in case of multiple files")
}

func ReuseGenerated(set *flag.FlagSet) *bool {
	return set.Bool("reuse-generated", false, "reuse existing .flatmod/generated instead regenerating")
}

// Lint does linting and kills itself on any errors
func Lint(file *modfile.File) {
	files, err := lint.FindFiles(file, file.Wd())
	if err != nil {
		fmt.Fprintf(os.Stderr, "flatmod: finding files: %v\n", err)
		os.Exit(1)
	}

	fmtErrs := lint.Lint(files)
	for _, fmtErr := range fmtErrs {
		fmt.Fprintf(os.Stderr, "%s\n", fmtErr)
	}

	if len(fmtErrs) > 0 {
		os.Exit(1)
	}
}
