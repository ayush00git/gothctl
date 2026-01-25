package cmd

import (
	"os"
	"fmt"
	"strings"
	
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/joho/godotenv"
)



var rootCmd = &cobra.Command{
	Use:   "gothctl",
	Short: "A brief description of your application",
	Long: `A longer description that spans multiple lines and likely contains
examples and usage of using your application. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,

	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Goth control system is online")
	},
}
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func initConfig() {

	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found");
	}

	viper.AddConfigPath(".")			// look for the config file in the project's root 
	viper.AddConfigPath("$HOME")	// look for the config file in the home directory
	
	viper.SetConfigName("gothctl")
	viper.SetConfigType("yaml")

	viper.SetEnvPrefix("GOTH")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("No config file found")
		} else {
			fmt.Println("Error reading the config file: ", err)
		}
	} else {
		fmt.Println("Config file used: ", viper.ConfigFileUsed())
	}
}
