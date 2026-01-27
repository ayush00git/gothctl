package cmd


import (
	"fmt"
	"os"
	"encoding/json"

	"gothctl/internals/db"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
	"go.mongodb.org/mongo-driver/bson"
	"github.com/manifoldco/promptui"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Command to display list of users",
	RunE: func(cmd *cobra.Command, args []string) error {
		var adminPass string
		var userName string
		var foundUser User
		var users = []User{}

		// prompt for username
		userNamePrompt := promptui.Prompt{
			Label: "UserName",
		}

		result, err := userNamePrompt.Run()
		if err != nil {
			fmt.Printf("Error running username prompt: %s", err)
			os.Exit(1)
		}
		userName = result
		
		// prompt for admin password
		adminPassPrompt := promptui.Prompt{
			Label: "Admin Password",
			Mask: ' ',
		}
		result, err = adminPassPrompt.Run()
		if err != nil {
			fmt.Printf("Error while running admin password prompt: %s", err)
			os.Exit(1)
		}
		adminPass = result

		collection, ctx, cancel := db.GetCollection("users")
		defer cancel()

		err = collection.FindOne(ctx, bson.M{"userName": userName}).Decode(&foundUser)
		if err != nil {
			fmt.Println("Access denied!")
		}
	
		if foundUser.Role != "admin" && foundUser.Role != "super-admin" {
			fmt.Println("Access denied!")
			os.Exit(1)
		}

		// comparing the password
		 err = bcrypt.CompareHashAndPassword([]byte(foundUser.Password), []byte(adminPass))
		if err != nil {
			fmt.Printf("Error comparing hash and password: %s", err)
			os.Exit(1)
		}

		cursor, err := collection.Find(ctx, bson.M{})
		if err != nil {
			fmt.Printf("Error iterating: %s", err)
			os.Exit(1)
		}
		defer cursor.Close(ctx)

		if err := cursor.All(ctx, &users); err != nil {
			fmt.Printf("Error fetching users: %s", err)
			os.Exit(1)
		}

		prettyJSON, err := json.MarshalIndent(users, "", " ")
		if err != nil {
			fmt.Println(err)
		}
		
		fmt.Printf("fetched users: \n%s\n", string(prettyJSON))

		return nil
	},
}

func init() {
	userCmd.AddCommand(listCmd)
}
