package follow

import (
	"fmt"
	"path/filepath"

	"github.com/JXSnack/flatmod/dependency"
	"github.com/JXSnack/flatmod/maven"
	"github.com/JXSnack/flatmod/modfile"
)

type Config struct {
	DuplicateStrategies map[string]string `json:"duplicateStrategies"`

	// FacetPlatform is the value used by the Minecraft development plugin to detect
	// what mod loader you're using.
	FacetPlatform string `json:"facetPlatform"`

	// Minecraft is the game version targeting the Mojang service.
	Minecraft string `json:"minecraft"`

	// Retain-ed files are the only files not deleted on Gradle workspace generation
	Retain []string `json:"retain"`

	// Extract-ed files are files extracted from the repository on project creation.
	// They are also removed when generating the Gradle workspace. File paths may include
	// flatmod properties.
	Extract map[string]string `json:"extract"`

	// Indirect dependencies are always loaded but never shown in the configuration
	Indirect Dependencies `json:"indirect"`

	// Init dependencies are used on flatmod project init and never regenerated
	Init Dependencies `json:"init"`

	// Gradle is a collection of some Gradle settings
	Gradle struct {
		// DependencyImpl is how dependencies are implemented in the gradle.build file.
		// The first parameter (e.g. %s) is replaced with the correctly gradle-formatted path.
		DependencyImpl string `json:"dependencyImpl"`
	} `json:"gradle"`
}

type Dependencies struct {
	Maven   []string `json:"maven"`
	Require []string `json:"require"`
}

func (c Config) IsExtracted(path string) bool {
	for extracted, _ := range c.Extract {
		if path == filepath.FromSlash(extracted) {
			return true
		}
	}
	return false
}

func ApplyConfigToFile(c Config, file *modfile.File) error {
	for _, indirect := range c.Indirect.Require {
		dep, err := dependency.Parse(indirect)
		if err != nil {
			return err
		}

		// no duplicates
		for _, installed := range file.Dependencies {
			if installed.Link == dep.Link {
				return fmt.Errorf("dependency %s already defined by follow repository", installed.Link)
			}
		}

		dep.Indirect = true
		file.Dependencies = append(file.Dependencies, dep)
	}

	for _, link := range c.Indirect.Maven {
		repo := maven.Repo{Link: link}

		// no duplicates
		for _, installed := range file.Mavens {
			if installed.Link == repo.Link {
				return fmt.Errorf("maven repository %s already defined by follow repository", installed.Link)
			}
		}

		repo.Indirect = true
		file.Mavens = append(file.Mavens, repo)
	}

	return nil
}

func ApplyInitConfigToFile(c Config, file *modfile.File) error {
	for _, init := range c.Init.Require {
		dep, err := dependency.Parse(init)
		if err != nil {
			return err
		}
		file.Dependencies = append(file.Dependencies, dep)
	}

	for _, link := range c.Init.Maven {
		repo := maven.Repo{Link: link}
		file.Mavens = append(file.Mavens, repo)
	}

	return nil
}
