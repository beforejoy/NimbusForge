package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "mycli",
	Short: "MyCLI is a sample command-line application",
	Long:  `MyCLI is a sample command-line application built with Cobra in Go.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to MyCLI! Use --help to see available commands.")
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Here you can define flags and configuration settings.
	// For example:
	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.mycli.yaml)")
}

// You can add more commands here and attach them to rootCmd.
// For example:
// var exampleCmd = &cobra.Command{
// 	Use:   "example",
// 	Short: "An example command",
// 	Run: func(cmd *cobra.Command, args []string) {
// 		fmt.Println("This is an example command")
// 	},
// }

// func init() {
// 	rootCmd.AddCommand(exampleCmd)
// }
