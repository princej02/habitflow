package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"habitflow/store"
	"strings"
)

var (
	description string
	freqStr     string
	interval    int
	target      int
)

func parseFrequency(s string) (store.Frequency, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch s {
	case "daily":
		return store.Daily, nil
	case "weekly":
		return store.Weekly, nil
	case "monthly":
		return store.Monthly, nil
	case "custom":
		return store.Custom, nil
	default:
		return 0, fmt.Errorf("invalid frequency: %s", s)
	}
}

var addCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new habit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// --- validate frequency ---
		frequency, err := parseFrequency(freqStr)
		if err != nil {
			return err
		}

		// --- target count: treat 0 as nil ---
		var targetPtr *int
		if target > 0 {
			targetPtr = &target
		}

		// --- create habit ---
		h := db.AddHabit(name, frequency, interval, targetPtr, description)

		fmt.Printf("Added habit #%d: %s\n", h.ID, h.Name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	addCmd.Flags().StringVarP(&description, "description", "d", "", "Description of the habit")
	addCmd.Flags().StringVarP(&freqStr, "frequency", "f", "daily", "Frequency: daily, weekly, monthly, custom")
	addCmd.Flags().IntVarP(&interval, "interval", "i", 0, "Interval days (used only for custom frequency)")
	addCmd.Flags().IntVarP(&target, "target", "t", 0, "Optional target count (e.g., 30 workouts)")
}
