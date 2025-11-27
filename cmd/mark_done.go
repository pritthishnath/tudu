/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strconv"
	"tudu/todo"

	"github.com/spf13/cobra"
)

// markDoneCmd represents the mark-done command
var markDoneCmd = &cobra.Command{
	Use:   "mark-done [list-name] [item-id]",
	Short: "Mark a todo item as completed",
	Long: `Marks a todo item as completed by its ID in the specified list.
You must provide the list name and the item ID to mark as done.`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		listName := args[0]
		idStr := args[1]

		id, err := strconv.Atoi(idStr)
		if err != nil {
			fmt.Printf("Invalid item ID: %s\n", idStr)
			return
		}

		todoList, exists := todo.GetList(listName)
		if !exists {
			fmt.Printf("List '%s' not found\n", listName)
			return
		}

		success := todoList.MarkDone(id)

		if success {
			fmt.Printf("Marked item #%d as completed in list '%s'\n", id, todoList.GetName())
		} else {
			fmt.Printf("Item #%d not found in list '%s'\n", id, todoList.GetName())
		}
	},
}

func init() {
	rootCmd.AddCommand(markDoneCmd)
}
