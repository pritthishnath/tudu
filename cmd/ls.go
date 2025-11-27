/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"tudu/todo"

	"github.com/spf13/cobra"
)

// lsCmd represents the ls command
var lsCmd = &cobra.Command{
	Use:   "ls [list-name]",
	Short: "List all items in a todo list",
	Long: `Displays all todo items in the specified list.
Shows item ID, title, and completion status.
If no list name is provided, shows all available lists.`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			// Show all available lists
			allLists := todo.GetAllLists()
			if len(allLists) == 0 {
				fmt.Println("No todo lists found")
				return
			}

			fmt.Println("Available todo lists:")
			for name, list := range allLists {
				itemCount := len(list.GetAll())
				fmt.Printf("- %s (%d items)\n", name, itemCount)
			}
			return
		}

		// Show items in specific list
		listName := args[0]
		todoList, exists := todo.GetList(listName)
		if !exists {
			fmt.Printf("List '%s' not found\n", listName)
			return
		}

		items := todoList.GetAll()
		fmt.Printf("Todo list: %s\n", todoList.GetName())
		if len(items) == 0 {
			fmt.Println("No items in this list")
			return
		}

		for _, item := range items {
			status := " "
			if item.Done {
				status = "✓"
			}
			fmt.Printf("[%d] %s %s\n", item.ID, status, item.Title)
		}
	},
}

func init() {
	rootCmd.AddCommand(lsCmd)
}
