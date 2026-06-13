package main

import (
	"fmt"
	"os"
	"strings"

	"neoassist/internal/cli"
	"neoassist/internal/version"
)

var (
	Version        string
	Commit         string
	PublisherName  string
	PublisherEmail string
)

func main() {
	if containsSelfUninstall(os.Args[1:]) {
		os.Exit(cli.SelfUninstall())
	}

	if Version != "" {
		version.Version = Version
	}
	if Commit != "" {
		version.Commit = Commit
	}
	if PublisherName != "" {
		version.PublisherName = PublisherName
	}
	if PublisherEmail != "" {
		version.PublisherEmail = PublisherEmail
	}

	rootCmd, cleanup, err := cli.NewRootCmd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "neoassist bootstrap error: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if cleanupErr := cleanup(); cleanupErr != nil {
			fmt.Fprintf(os.Stderr, "neoassist cleanup error: %v\n", cleanupErr)
		}
	}()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "neoassist error: %v\n", err)
		os.Exit(1)
	}
}

func containsSelfUninstall(args []string) bool {
	for _, arg := range args {
		trimmed := strings.TrimSpace(arg)
		if trimmed == "--selfuninstall" {
			return true
		}
	}
	return false
}
