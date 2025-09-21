package cmd

import "github.com/spf13/cobra"

var port string

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start server",
	Run: func(cmd *cobra.Command, args []string) {
		startServer()
	},
}

func init() {
	serverCmd.Flags().StringVarP(&port, "port", "p", "8080", "server port")
	rootCmd.AddCommand(serverCmd)
}

func startServer() {

}
