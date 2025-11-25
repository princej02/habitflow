package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [id|name]",
	Short: "Mark a habit as completed",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ref := args[0] // can be ID or name

		if err := db.MarkDone(ref); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		fmt.Printf("Habit '%s' marked as completed.\n", ref)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
