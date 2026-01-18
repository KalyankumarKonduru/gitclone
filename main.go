package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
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
	case "hash-object":
		hashObject()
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

func hashObject() {
	if len(os.Args) < 4 {
		fmt.Println("usage: mygit hash-object -w <file>")
		os.Exit(1)
	}

	flag := os.Args[2]
	if flag != "-w" {
		fmt.Println("usage: mygit hash-object -w <file>")
		os.Exit(1)
	}

	filepath := os.Args[3]

	content, err := os.ReadFile(filepath)
	if err != nil {
		fmt.Printf("failed to read file: %s\n", err)
		os.Exit(1)
	}

	header := fmt.Sprintf("blob %d\x00", len(content))
	store := append([]byte(header), content...)

	hash := sha1.Sum(store)
	hashStr := fmt.Sprintf("%x", hash)

	var compressed bytes.Buffer
	w := zlib.NewWriter(&compressed)
	w.Write(store)
	w.Close()

	objectDir := fmt.Sprintf(".git/objects/%s", hashStr[:2])
	err = os.MkdirAll(objectDir, 0755)
	if err != nil {
		fmt.Printf("failed to create object dir: %s\n", err)
		os.Exit(1)
	}

	objectPath := fmt.Sprintf(".git/objects/%s/%s", hashStr[:2], hashStr[2:])
	err = os.WriteFile(objectPath, compressed.Bytes(), 0644)
	if err != nil {
		fmt.Printf("failed to write object: %s\n", err)
		os.Exit(1)
	}

	fmt.Println(hashStr)
}
