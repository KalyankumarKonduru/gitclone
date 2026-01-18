package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: mygit <command>")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "init":
		initRepo()
	default:
		fmt.Printf("unknown command: %s\n", command)
		os.Exit(1)
	}
}

func initRepo() {
	err := os.Mkdir(".git", 0755)
	if err != nil {
		fmt.Printf("failed to create .git: %s\n", err)
		os.Exit(1)
	}

	err = os.Mkdir(".git/objects", 0755)
	if err != nil {
		fmt.Printf("failed to create objects: %s\n", err)
		os.Exit(1)
	}

	err = os.MkdirAll(".git/refs/heads", 0755)
	if err != nil {
		fmt.Printf("failed to create refs/heads: %s\n", err)
		os.Exit(1)
	}

	headContent := []byte("ref: refs/heads/master\n")
	err = os.WriteFile(".git/HEAD", headContent, 0644)
	if err != nil {
		fmt.Printf("failed to create HEAD: %s\n", err)
		os.Exit(1)
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("failed to get current directory: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("Initialized empty Git repository in %s/.git/\n", cwd)
}
