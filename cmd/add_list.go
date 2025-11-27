/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"tudu/todo"

	"github.com/spf13/cobra"
)

// addListCmd represents the add-list command
var addListCmd = &cobra.Command{
	Use:   "add-list [name]",
	Short: "Create a new todo list",
	Long: `Creates a new todo list with the specified name and displays the current items.
This command initializes a new todo list that you can add items to.`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		todoList := todo.NewList(name)
		fmt.Printf("Created new todo list: %s\n", todoList.GetName())
		fmt.Printf("Current items: %d\n", len(todoList.GetAll()))
	},
}

func init() {
	rootCmd.AddCommand(addListCmd)
}
