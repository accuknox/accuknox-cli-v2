package cmd

import (
	"fmt"

	"github.com/accuknox/accuknox-cli-v2/pkg/deboard"
	"github.com/accuknox/accuknox-cli-v2/pkg/logger"
	"github.com/spf13/cobra"
)

var (
	cleanupAppArmorProfile bool
	cleanupAgents          bool
	cleanupDryRun          bool
)

// vmCleanupCmd represents the vm cleanup command.
var vmCleanupCmd = &cobra.Command{
	Use:               "cleanup",
	Short:             "Clean up VM resources",
	Long:              "Clean up VM resources. Agent file cleanup requires deboarding first. AppArmor profile cleanup requires KubeArmor to be stopped.",
	Example:           "  sudo knoxctl vm cleanup --agents --dry-run\n  sudo knoxctl vm cleanup --agents\n  sudo knoxctl vm cleanup --agents --apparmor-profile",
	Args:              cobra.NoArgs,
	PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
	RunE: func(cmd *cobra.Command, args []string) error {
		if !cleanupAppArmorProfile && !cleanupAgents {
			return fmt.Errorf("no cleanup option selected; use --agents or --apparmor-profile")
		}
		if cleanupAgents {
			if err := deboard.CleanupAgentFiles(cmd.Context(), cmd.OutOrStdout(), cleanupDryRun); err != nil {
				return err
			}
		}
		if !cleanupAppArmorProfile {
			return nil
		}
		if cleanupDryRun {
			fmt.Fprintln(cmd.OutOrStdout(), "Would remove KubeArmor AppArmor profiles.")
			return nil
		}

		err := deboard.CleanupAppArmorProfiles()
		if err != nil {
			return err
		}
		logger.PrintSuccess("KubeArmor AppArmor profiles removed successfully.")
		return nil
	},
}

func init() {
	vmCleanupCmd.Flags().BoolVar(&cleanupAgents, "agents", false, "Remove residual agent and scanner files after deboarding (Docker or systemd)")
	vmCleanupCmd.Flags().BoolVar(&cleanupAppArmorProfile, "apparmor-profile", false, "Remove KubeArmor AppArmor profiles")
	vmCleanupCmd.Flags().BoolVar(&cleanupDryRun, "dry-run", false, "Show cleanup without removing resources")
	vmCmd.AddCommand(vmCleanupCmd)
}
