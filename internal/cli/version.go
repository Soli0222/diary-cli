package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "バージョンを表示",
		Run: func(*cobra.Command, []string) {
			fmt.Println("diary-cli " + Version)
		},
	}
}
