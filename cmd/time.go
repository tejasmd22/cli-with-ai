package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func init() {
	timeCmd := &cobra.Command{
		Use:   "time",
		Short: "Shows current time",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Current time is: %s\n", time.Now().Format("03:04 PM"))
		},
	}
	rootCmd.AddCommand(timeCmd)
}
