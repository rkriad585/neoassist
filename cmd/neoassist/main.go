package main

import (
	"fmt"
	"os"

	"neoassist/internal/cli"
)

func main() {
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
