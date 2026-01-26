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
	Short: "A cli control system for managing the goth microservice",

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

	home, err := os.UserHomeDir()
	cobra.CheckErr(err)
	
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found");
	}

	viper.AddConfigPath(home)			// look for the config file in the home directory
	viper.AddConfigPath(".")			// look for the config file in the project's root 
	
	viper.SetConfigName(".gothctl")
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
