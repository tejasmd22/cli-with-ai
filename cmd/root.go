package cmd

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tejasmd22/cli-with-ai/ai"
	"github.com/tejasmd22/cli-with-ai/utils"
)

var rootCmd = &cobra.Command{
	Use:   "great",
	Short: "Great CLI that greets and shows date/time with AI integration",
	Long: `Great CLI supports both structured commands and natural language prompts.

Examples:
  great Tejas -d -t          # Structured: greet Tejas with date and time
  great Tejas -d             # Structured: greet Tejas with date
  great Tejas -t             # Structured: greet Tejas with time
  great Tejas                # Structured: greet Tejas
  great "My name is Tejas, what's the time?"  # Natural language prompt`,
	Args: cobra.ArbitraryArgs, // Allow any number of arguments
	RunE: func(cmd *cobra.Command, args []string) error {
		// If no args provided, show help
		if len(args) == 0 {
			return cmd.Help()
		}

		input := strings.Join(args, " ")
		showDate, _ := cmd.Flags().GetBool("date")
		showTime, _ := cmd.Flags().GetBool("time")

		// Check if any flags are present - if so, treat as structured command
		flagsPresent := showDate || showTime
		
		// Detect if input looks like a structured command (single word name) or natural language
		isStructuredName := len(args) == 1 && regexp.MustCompile(`^\w+$`).MatchString(args[0])
		
		if flagsPresent || isStructuredName {
			// Structured command mode
			name := args[0]
			if !regexp.MustCompile(`^\w+$`).MatchString(name) {
				fmt.Println("For structured commands, please provide a valid name (single word)")
				return nil
			}
			
			opts := utils.GreetingOptions{
				Name:     utils.ToTitle(name),
				ShowDate: showDate,
				ShowTime: showTime,
			}
			
			fmt.Println("🎯 Structured command mode")
			fmt.Println(utils.GenerateGreeting(opts))
		} else {
			// Natural language prompt mode
			fmt.Println("🤖 Natural language mode...")
			
			// Try AI parsing first if API key is available
			if parser := ai.NewHFIntentParser(); parser != nil {
				if opts, err := parser.ParseIntent(input); err == nil {
					fmt.Println("✨ AI parsed your request:")
					fmt.Println(utils.GenerateGreeting(opts))
					return nil
				} else {
					fmt.Printf("AI parsing failed, using fallback: %v\n", err)
				}
			}
			
			// Fallback to regex parsing
			opts, err := ai.ParseWithFallback(input)
			if err != nil {
				fmt.Printf("Error parsing prompt: %v\n", err)
				return nil
			}
			
			fmt.Println("🔍 Parsed with regex fallback:")
			fmt.Println(utils.GenerateGreeting(opts))
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolP("date", "d", false, "Show current day")
	rootCmd.PersistentFlags().BoolP("time", "t", false, "Show current time")
}
