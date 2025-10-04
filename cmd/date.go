package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	dateCmd := &cobra.Command{
		Use:   "date",
		Short: "Shows current day",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Today is: %s\n", time.Now().Weekday())
		},
	}
	rootCmd.AddCommand(dateCmd)
}
