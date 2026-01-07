package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/phillip-england/lean/pkg/compiler"
	"github.com/phillip-england/lean/pkg/scaffolder"
	"github.com/phillip-england/lean/pkg/tailwind" // Import the new package
	"github.com/phillip-england/lean/pkg/watcher"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "init":
		if len(os.Args) < 3 {
			fmt.Println("Usage: lean init <project-name>")
			os.Exit(1)
		}
		projectName := os.Args[2]
		fmt.Printf("Initializing project '%s'...\n", projectName)
		if err := scaffolder.Init(projectName); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Project created!")
		fmt.Printf("cd %s\nlean watch\n", projectName)

	case "build":
		projectPath, _ := os.Getwd()
		if len(os.Args) > 2 {
			projectPath = filepath.Join(projectPath, os.Args[2])
		}
		fmt.Printf("Building project in: %s\n", projectPath)

		// 1. Compile HTML (cleans dist folder)
		if err := compiler.Build(projectPath); err != nil {
			fmt.Printf("HTML Build error: %v\n", err)
			os.Exit(1)
		}

		// 2. Compile Tailwind (Downloads -> Runs -> Deletes)
		if err := tailwind.BuildOneOff(projectPath); err != nil {
			fmt.Printf("Tailwind Build error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Build complete in /dist")

	case "watch":
		projectPath, _ := os.Getwd()
		if len(os.Args) > 2 {
			projectPath = filepath.Join(projectPath, os.Args[2])
		}
		fmt.Printf("Starting watch mode in: %s\n", projectPath)

		// Initial HTML build
		if err := compiler.Build(projectPath); err != nil {
			fmt.Printf("Initial build error: %v\n", err)
		}

		done := make(chan bool)
		watcher.Start(projectPath)
		<-done

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  lean init <name>       Create a new project")
	fmt.Println("  lean build [path]      Build the project once")
	fmt.Println("  lean watch [path]      Watch for changes and rebuild")
}
