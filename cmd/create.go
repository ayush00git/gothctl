package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/manifoldco/promptui"
)

var createCmd = &cobra.Command{
	Use: "create [email]",
	Short: "Command to create a user in goth",
	// Args: cobra.ExactArgs(1),   // when we want exactly 1 argument
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args[] string) error {	
		var email string

		if len(args) > 0 {
			email = args[0]
		} else {
			prompt := promptui.Prompt{
				Label: "User Email",
				Validate: func(input string) error {
					if !strings.Contains(input, "@") {
						return fmt.Errorf("Not a valid email")
					}
					return nil
				},
			}

			result, err := prompt.Run()
			if err != nil {
				fmt.Println("Prompt failed: ", err)
				os.Exit(1)
			}
			email = result
		}

		fmt.Printf("creating user with email: %s...\n", email)
		fmt.Println("User created successfully!")
		
		items := []string{"user", "guest", "admin", "super admin"}
		
		prompt := promptui.Select{
			Label: "Select your role",
			Items: items,
		}
		
		_, result, err := prompt.Run()
		if err != nil {
			fmt.Println("Error running the command: ", err)
			os.Exit(1)
		}
		fmt.Println("Assigning role:", result)
		
		return nil
	},
}

func init() {
	userCmd.AddCommand(createCmd)
}

