package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id|name]",
	Short: "Delete a habit by ID or name",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ref := args[0] // ID or name

		// Resolve the habit to display a proper confirmation
		h, _, err := db.ResolveHabitRef(ref)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		if err := db.DeleteHabit(ref); err != nil {
			fmt.Printf("Error deleting habit: %v\n", err)
			return
		}

		fmt.Printf("Habit '%s' (ID #%d) deleted.\n", h.Name, h.ID)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
