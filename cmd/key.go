/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

//var keyName string

// keyCmd represents the key command
var KeyCmd = &cobra.Command{
	Use:   "key",
	Short: "Put Key of Key Value pair",
	Long: `This is key of kv pair where this is used to search the Value`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args)<1 {
			log.Fatal("not specified any key")
		}
		argument := args[0]

		fmt.Println(argument)
		val, err := GetValueByKey("secrets.txt", argument)

		if err != nil {
			fmt.Println("Error: ", err)
		} else {
			fmt.Println("Value:", val)
		}
	},
}

func init() {
//	KeyCmd.PersistentFlags().String("key", "", "key insert command")
	rootCmd.AddCommand(KeyCmd)
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// keyCmd.PersistentFlags().String("foo", "", "A help for foo")
	
	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
//	KeyCmd.Flags().StringVarP(&keyName, "name", "n", "", "Name of key")
}
