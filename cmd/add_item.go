/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"tudu/todo"

	"github.com/spf13/cobra"
)

// addItemCmd represents the add-item command
var addItemCmd = &cobra.Command{
	Use:   "add-item [list-name] [title]",
	Short: "Add an item to todo list",
	Long: `Adds a new todo item with the specified title to the named todo list.
You must provide both the list name and the item title.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		listName := args[0]
		title := args[1]
		todoList, exists := todo.GetList(listName)
		if !exists {
			todoList = todo.NewList(listName)
			fmt.Printf("Created new list '%s'\n", listName)
		}
		item := todoList.Add(title)
		fmt.Printf("Added todo item #%d to list '%s': %s\n", item.ID, todoList.GetName(), item.Title)
		fmt.Printf("Total items in list: %d\n", len(todoList.GetAll()))
	},
}

func init() {
	rootCmd.AddCommand(addItemCmd)
}
