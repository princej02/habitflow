package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"habitflow/store"
	"os"
)

var (
	storePath string
	prettify bool
	db *store.HabitStore
)

var rootCmd = &cobra.Command{
	Use: "habitflow",
	Short: "A minimalistic CLI habit tracker.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		db, err = store.Load(storePath)
		return err
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		return db.Save(storePath)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&storePath, "file", "db.json", "path to the habit database JSON file")
	rootCmd.PersistentFlags().BoolVar(&prettify, "pretty", false, "Pretty print output")
}