package cmd

import (
	"errors"
	"fmt"

	"github.com/accuknox/accuknox-cli-v2/pkg/deboard"
	"github.com/accuknox/accuknox-cli-v2/pkg/logger"
	"github.com/accuknox/accuknox-cli-v2/pkg/onboard"
	"github.com/spf13/cobra"
)

// deboardNodeCmd represents the deboardNode command
var deboardNodeCmd = &cobra.Command{
	Use:   "node",
	Short: "Deboard a worker node",
	Long:  "Deboard a worker node",
	RunE: func(cmd *cobra.Command, args []string) error {
		if vmMode == "" {
			vmMode = onboard.VMMode_Systemd
			if onboard.IsDeployed(onboard.VMMode_Docker) {
				vmMode = onboard.VMMode_Docker
			}
		}
		if vmMode != onboard.VMMode_Systemd && vmMode != onboard.VMMode_Docker {
			return fmt.Errorf("vm mode: %s invalid, accepted values (docker/systemd)", vmMode)
		}
		_, err := deboard.Deboard(onboard.NodeType_WorkerNode, vmMode, dryRun)
		if disableVMScan && !dryRun {
			err = errors.Join(err, deboard.UninstallScannersWithOutput(cmd.Context(), cmd.OutOrStdout()))
		}
		if err != nil {
			return fmt.Errorf("worker node deboarding partially failed; successful removals are listed above:\n%w", err)
		}
		logger.PrintSuccess("Worker node deboarded successfully.")
		return nil
	},
}

func init() {
	deboardVMCmd.AddCommand(deboardNodeCmd)
}
