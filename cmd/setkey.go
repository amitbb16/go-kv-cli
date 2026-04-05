/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// setkeyCmd represents the setkey command
var SetKeyCmd = &cobra.Command{
	Use:   "setkey",
	Short: "Writes new kv to files",
	Long: `This is flag for adding kv to a file`,
	Run: func(cmd *cobra.Command, args []string) {
		secfile := "secrets.txt"
		keyArg := args[0]
		valueArg := args[1]
		if len(args) == 2 {
			fmt.Printf("Key is %s, Value is %s",keyArg,valueArg)
			_, err := SetKeyValue(secfile, keyArg, valueArg)
				if err != nil {
					fmt.Println(err)
			}
		} else {
			fmt.Println("Enter only two args")
		}

	},
}

func init() {
	rootCmd.AddCommand(SetKeyCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// setkeyCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// setkeyCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
