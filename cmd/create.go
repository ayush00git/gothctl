package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use: "create [email]",
	Short: "Command to create a user in goth",
	// Args: cobra.ExactArgs(1),   // basic validation
	Args: func(cmd *cobra.Command, args[] string) error {
		if len(args) < 1 {
			return fmt.Errorf("Email address is required as an argument")
		}
		if !strings.Contains(args[0], "@") {
			return fmt.Errorf("Please enter an valid email")
		}
		return nil
	},

	RunE: func(cmd *cobra.Command, args[] string) error {	
		email := args[0]

		fmt.Printf("creating user with email: %s...\n", email)
		fmt.Println("User created successfully!")
	
		return nil
	},
}

func init() {
	userCmd.AddCommand(createCmd)
}

