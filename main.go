package main

import (
	"github.com/arisnotargon/august_mizuki/conf"
	"github.com/davecgh/go-spew/spew"
	"github.com/spf13/cobra"
)

var cmdRun = &cobra.Command{
	Use:   "run",
	Short: "Run ",
	Long:  "Run ",
	Run: func(cmd *cobra.Command, args []string) {
		run()
	},
}

func run() {
	spew.Dump("Running August Mizuki service...")
	spew.Dump("Configuration file:", configFile)
	config, err := conf.ReadConfig(configFile)
	spew.Dump(config, err)

}

var (
	configFile string
)

func main() {
	cmdRun.Flags().StringVarP(&configFile, "config", "c", "", "Path to the configuration file")
	if err := cmdRun.Execute(); err != nil {
		panic(err)
	}
}
