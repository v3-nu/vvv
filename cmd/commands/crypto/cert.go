package crypto

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/v3-nu/vvv/cmd/utils"
	"golang.org/x/term"
)

func PfxToPem(cmd *cobra.Command) {
	command := &cobra.Command{
		Use:     "pfx-to-pem [path-to-pfx-file]",
		Aliases: []string{"pfx2pem", "p2p"},
		Short:   "Convert a pfx file to a set of PEM files (.key, .nopass.key, .crt, .ca.crt, .fullchain.pem)",
		Args:    cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			path := args[0]

			fmt.Println("Enter password:")
			password, err := term.ReadPassword(int(syscall.Stdin))
			if err != nil {
				fmt.Println("Error reading password:", err)
				os.Exit(1)
			}

			filename := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".pfx"), ".p12")
			newFilepath := filepath.Join(filepath.Dir(path), filename)

			nodes := ""
			nodesFlag, err := cmd.Flags().GetBool("nodes")
			if err == nil && nodesFlag {
				confirmFlag, err := cmd.Flags().GetBool("confirm")
				if err != nil || !confirmFlag {
					fmt.Println("Confirm you want to save the private keys without a password")
					res, err := bufio.NewReader(os.Stdin).ReadString('\n')
					if err != nil {
						fmt.Println("Error reading confirmation:", err)
						os.Exit(1)
					}
					if !strings.HasPrefix(strings.ToLower(res), "y") {
						fmt.Println("Exiting...")
						os.Exit(0)
					}
				}

				nodes = "-nodes"
			}

			os.Setenv("VVV_PFX_PASS", string(password))
			utils.RunBash(`openssl pkcs12 -in "%s" -out "%s" -nocerts %s -passin env:VVV_PFX_PASS -passout env:VVV_PFX_PASS`, path, newFilepath+".key", nodes)
			utils.RunBash(`openssl pkcs12 -in "%s" -out "%s" %s -passin env:VVV_PFX_PASS -passout env:VVV_PFX_PASS`, path, newFilepath+".combined.pem", nodes)
			utils.RunBash(`openssl pkcs12 -in "%s" -out "%s" -nokeys -clcerts -passin env:VVV_PFX_PASS`, path, newFilepath+".crt")
			utils.RunBash(`openssl pkcs12 -in "%s" -out "%s" -nokeys -cacerts -passin env:VVV_PFX_PASS`, path, newFilepath+".ca.crt")
			utils.RunBash(`openssl pkcs12 -in "%s" -out "%s" -nokeys -passin env:VVV_PFX_PASS`, path, newFilepath+".fullchain.pem")
		},
	}

	command.Flags().BoolP("nodes", "n", false, "Include this flag if you want the resulting private keys to be saved without a password")
	command.Flags().BoolP("confirm", "c", false, "Include this flag to not prompt about saving the private keys without a password")

	cmd.AddCommand(
		command,
	)
}
