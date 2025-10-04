package utils

import (
	"fmt"
	"strings"
	"time"
)

// GreetingOptions holds the parsed options for greeting
type GreetingOptions struct {
	Name     string
	ShowDate bool
	ShowTime bool
}

// GreetOptions is an alias for GreetingOptions for compatibility
type GreetOptions = GreetingOptions

// Alternative struct name with ShowDay for compatibility
type GreetOptionsWithDay struct {
	Name     string
	ShowDay  bool
	ShowTime bool
}

// ConvertToGreetingOptions converts GreetOptionsWithDay to GreetingOptions
func ConvertToGreetingOptions(opts GreetOptionsWithDay) GreetingOptions {
	return GreetingOptions{
		Name:     opts.Name,
		ShowDate: opts.ShowDay,
		ShowTime: opts.ShowTime,
	}
}

// GenerateGreeting creates a greeting message based on options
func GenerateGreeting(opts GreetingOptions) string {
	if opts.Name == "" {
		opts.Name = "there"
	}

	message := fmt.Sprintf("Hello %s!", opts.Name)
	
	if opts.ShowDate {
		message += fmt.Sprintf(" Today is %s", time.Now().Weekday())
	}
	
	if opts.ShowTime {
		message += fmt.Sprintf(" It's %s", time.Now().Format("03:04 PM"))
	}
	
	return message
}

// ToTitle capitalizes the first letter of a string
func ToTitle(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}
