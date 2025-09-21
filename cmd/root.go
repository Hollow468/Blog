package cmd

import (
	"os"

	"github.com/labstack/gommon/log"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "cmd",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Warnf(err.Error())
		os.Exit(1)
	}
}
