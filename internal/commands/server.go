/*
Copyright © 2021 michaelpeterswa
*/
package commands

import (
	"github.com/michaelpeterswa/alpine/internal/server/blockchain"
	"github.com/spf13/cobra"
)

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the Alpine Blockchain Server",
	Long:  `The server for processing the Alpine blockchain.`,
	Run: func(cmd *cobra.Command, args []string) {
		blockchain.Run(cmd)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.PersistentFlags().Int64P("tpb", "b", 2, "Transactions Per Block")
	serverCmd.PersistentFlags().Int64P("circulation", "c", 0, "Initial Coins in Circulation")
	serverCmd.PersistentFlags().IntP("difficulty", "d", 3, "Mining Difficulty (number of leading zeros)")
	serverCmd.PersistentFlags().Float64P("block-reward", "r", 50.0, "Block reward for miners")
	serverCmd.PersistentFlags().Int64P("max-supply", "m", 21000000, "Maximum coin supply")
}
