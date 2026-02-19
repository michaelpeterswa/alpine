/*
Copyright © 2021 michaelpeterswa
*/
package commands

import (
	"log"

	"github.com/michaelpeterswa/alpine/internal/miner"
	"github.com/spf13/cobra"
)

// mineCmd represents the mine command
var mineCmd = &cobra.Command{
	Use:   "mine",
	Short: "Mine blocks for the Alpine blockchain",
	Long:  `Connect to an Alpine blockchain server and mine blocks by performing proof-of-work.`,
	Run: func(cmd *cobra.Command, args []string) {
		serverURL, err := cmd.Flags().GetString("server")
		if err != nil {
			log.Fatal("failed to get server flag:", err)
		}

		minerAddress, err := cmd.Flags().GetString("miner-address")
		if err != nil {
			log.Fatal("failed to get miner-address flag:", err)
		}

		if minerAddress == "" {
			log.Fatal("miner-address is required (use --miner-address or -a)")
		}

		continuous, err := cmd.Flags().GetBool("continuous")
		if err != nil {
			log.Fatal("failed to get continuous flag:", err)
		}

		err = miner.Mine(serverURL, minerAddress, continuous)
		if err != nil {
			log.Fatal("mining failed:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(mineCmd)
	mineCmd.Flags().StringP("server", "s", "http://localhost:8080", "Alpine blockchain server URL")
	mineCmd.Flags().StringP("miner-address", "a", "", "Address to receive mining rewards (required)")
	mineCmd.Flags().BoolP("continuous", "c", false, "Continuously mine blocks")
}
