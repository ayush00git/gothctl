package cmd

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

var port string

var serveCmd = &cobra.Command{
	Use: "serve",
	Short: "Command for running the goth server",
	Long: "Starts the goth server and listens for the incoming http requests",
	RunE: func(cmd *cobra.Command, args []string) error {
	
		fmt.Println("Starting the goth server")

		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "Initiating the goth server")
		})
		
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
	serveCmd.Flags().StringVarP(&port, "port", "p", "8080", "Port on which the goth listens")
}

