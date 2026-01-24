package cmd

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var port string

var serveCmd = &cobra.Command{
	Use: "serve",
	Short: "Command for running the goth server",
	Long: "Starts the goth server and listens for the incoming http requests",
	RunE: func(cmd *cobra.Command, args []string) error {
	
		fmt.Println("Starting the goth server")

		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "goth server's health status: OK")
		})

		// variablr port will now come from the config file
		port := viper.GetString("server.port")

		addr := ":" + port
		fmt.Printf("Server started on port: %s\n", port)

		if err := http.ListenAndServe(addr, nil); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().StringP("port", "p", "8080", "Port on which the goth listens")
	
	// Bind it to viper
	viper.BindPFlag("server.port", serveCmd.Flags().Lookup("port"))
}

