package cmd

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
	

	"gothctl/internals/db"

	"golang.org/x/crypto/bcrypt"
	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID				primitive.ObjectID		`bson:"_id, omitempty"`
	UserName		string					`bson:"userName"`
	Email			string					`bson:"email"`
	Role			string					`bson:"role"`
	Password		string					`bson:"password"`
	CreatedAt		time.Time				`bson:"created_at"`
}

var createCmd = &cobra.Command{
	Use: "create",
	Short: "Command to create a user in goth",
	RunE: func(cmd *cobra.Command, args[] string) error {
		
		// inputs
		var userName string
		var email string
		var role string
		var password string
		
		// prompt for userName
		userNamePrompt := promptui.Prompt{
			Label: "Username: ",
			Validate: func(input string) (error) {
				if len(input) < 5 {
					return fmt.Errorf("Too small userName (aleast 5 characters required)")
				}
				return nil
			},
		}

		result, err := userNamePrompt.Run()
		if err != nil {
			fmt.Println("Error running the username prompt: ", err)
			os.Exit(1)
		}
		userName = result

		// prompt for email
		emailPrompt := promptui.Prompt{
			Label: "Email",
			Validate: func(input string) (error){
				if !strings.Contains(input, "@"){
					return fmt.Errorf("Invalid email")
				}
				return nil
			},
		}

		result, err = emailPrompt.Run()
		if err != nil {
			fmt.Printf("Error running the email prompt: ", err)
			os.Exit(1)
		}
		email = result

		// prompt for role
		rolePrompt := promptui.Select{
			Label: "Role",
			Items: []string{"user", "admin", "super-admin"},
		}

		_, result, err = rolePrompt.Run()
		if err != nil {
			fmt.Printf("Error running the role prompt: ", err)
		}
		role = result

		// prompt for password
		passwordPrompt := promptui.Prompt{
			Label: "Password",
			Validate: func(input string) (error) {
				if len(input) < 7 {
					return fmt.Errorf("Atleast 7 characters password is valid")
				}
				return nil
			},
		}

		result, err = passwordPrompt.Run()
		if err != nil {
			fmt.Printf("Error running the password prompt: ", err)
			os.Exit(1)
		}
		password = result

		collection, ctx, cancel := db.GetCollection("users")
		defer cancel()
		
		Id := primitive.NewObjectID()

		newUser := User{
			ID: Id,
			UserName: userName,
			Email: email,
			Role: role,
			Password: password,
			CreatedAt: time.Now(),
		}
		_, err = collection.InsertOne(ctx, newUser)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("User created!")
		return nil
	},
}

func init() {
	userCmd.AddCommand(createCmd)
}
