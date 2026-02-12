package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gallery",
	Short: "Scout gallery maintenance CLI",
	Long:  "A tool for managing the troop's photo gallery - find missing albums, refresh thumbnails, and sync data.",
}

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// Only log if the file actually exists but couldn't be loaded
		if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Error loading .env file: %v\n", err)
		}
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
