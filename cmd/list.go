package cmd

import (
	"encoding/json"
	"fmt"
	"habitflow/store"
	"time"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all habits",
	Run: func(cmd *cobra.Command, args []string) {
		habits := db.ListHabits()

		if prettify { // global flag from root.go
			b, _ := json.MarshalIndent(habits, "", "  ")
			fmt.Println(string(b))
			return
		}

		now := time.Now()

		for _, h := range habits {
			status := "⏳" // default: not completed

			if h.LastDone != nil {
				switch h.Frequency {
				case store.Daily:
					if sameDay(*h.LastDone, now) {
						status = "✔️"
					}
				case store.Weekly:
					if sameWeek(*h.LastDone, now) {
						status = "✔️"
					}
				case store.Monthly:
					if sameMonth(*h.LastDone, now) {
						status = "✔️"
					}
				case store.Custom:
					if int(now.Sub(*h.LastDone).Hours()/24) < h.IntervalDays {
						status = "✔️"
					}
				}
			}

			// Build display string with progress if target exists
			display := h.Name
			if h.TargetCount != nil {
				display = fmt.Sprintf("%s %d/%d", h.Name, h.CurrentCount, *h.TargetCount)
			}

			fmt.Printf("[%s] #%d %s\n", status, h.ID, display)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

// --- helpers ---
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func sameWeek(a, b time.Time) bool {
	ay, aw := a.ISOWeek()
	by, bw := b.ISOWeek()
	return ay == by && aw == bw
}

func sameMonth(a, b time.Time) bool {
	ay, am, _ := a.Date()
	by, bm, _ := b.Date()
	return ay == by && am == bm
}
