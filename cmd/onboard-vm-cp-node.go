package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/accuknox/accuknox-cli-v2/pkg/common"
	"github.com/accuknox/accuknox-cli-v2/pkg/logger"
	"github.com/accuknox/accuknox-cli-v2/pkg/onboard"
	"github.com/accuknox/accuknox-cli-v2/pkg/vm"
	"github.com/spf13/cobra"
)

var (
	// essential flags
	ppsHost     string
	knoxGateway string

	// non-essential
	spireTrustBundle string
	enableLogs       bool

	// access-key flags
	accessKey     string
	vmName        string
	tokenURL      string
	tokenEndpoint string

	deployRMQ bool

	enableHostPolicyDiscovery bool
	enableHardeningAgent      bool

	proxy         onboard.Proxy
	imageVersions = &onboard.ImageVersions{}
)

// cpNodeCmd represents the init command
var cpNodeCmd = &cobra.Command{
	Use:   "cp-node",
	Short: "Initialize a control plane node for onboarding onto SaaS",
	Long:  "Initialize a control plane node for onboarding onto SaaS",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if enableVMScan {
			if err := validateLegacyRRAFlags(cmd); err != nil {
				return err
			}
		}
		if err := validateOnboardScanners(cmd); err != nil {
			return err
		}
		inspectionOptions := options
		inspectionOptions.Print = printInspectOutput

		if err := vm.InspectVM(&inspectionOptions); err != nil {
			return err
		}

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		// validate environment for pre-requisites
		var (
			cc  onboard.ClusterConfig
			err error
		)

		_, err = cc.ValidateEnv()

		if vmMode == "" {
			if err == nil {
				vmMode = onboard.VMMode_Docker
			} else {
				logger.Warn("warning: Docker requirements did not match:\n%s.\nFalling back to systemd mode for installation.\n", err.Error())
				vmMode = onboard.VMMode_Systemd
			}
		} else if vmMode == onboard.VMMode_Docker && err != nil {
			// docker mode specified explicitly but requirements didn't match
			logger.Error("failed to validate environment:\n%s", err.Error())
			return err
		}

		if spireHost == "" {
			logger.Error("SPIRE host is required")
			return fmt.Errorf("SPIRE host is required")
		}

		if clusterName != "" && topicPrefix == "" {
			topicPrefix = clusterName
		}

		var (
			configDumpPath string
			mode           onboard.VMMode
		)

		switch vmMode {
		case onboard.VMMode_Systemd:
			mode = onboard.VMMode_Docker
			err := os.Mkdir(common.SystemdKnoxctlDir, 0o755) // #nosec G301 need for archiving and file operations
			if err != nil && !os.IsExist(err) {
				return err
			}

			configDumpPath = filepath.Join(common.SystemdKnoxctlDir, common.KnoxctlConfigFilename)
			err = logger.SetOut(filepath.Join(common.SystemdKnoxctlDir, common.KnoxctlLogFilename))
			if err != nil {
				logger.Warn("failed to set log output file: %s", err.Error())
			}
			logger.Debug("===\n%s - Running %s", time.Now().Format(time.RFC3339), strings.Join(os.Args, " "))
		case onboard.VMMode_Docker:
			mode = onboard.VMMode_Systemd
			// TODO
			defaultConfigPath, err := common.GetDefaultConfigPath()
			if err == nil {
				configDumpPath = filepath.Join(defaultConfigPath, common.KnoxctlConfigFilename)
			}
		}

		if onboard.IsDeployed(mode) {
			return fmt.Errorf("KubeArmor is already running in %v mode on this node", mode)
		}

		vmConfig, err := onboard.CreateClusterConfig(onboard.ClusterType_VM, userConfigPath, vmMode, imageVersions, releaseVersion,
			nodeAddr, dryRun,
			false, deployRMQ, imagePullPolicy, visibility, hostVisibility, sumEngineVisibility, audit, block, hostAudit, hostBlock,
			alertThrottling, maxAlertPerSec, throttleSec,
			cidr, secureContainers, skipBTF, systemMonitorPath, rmqAddress, deploySumEngine, registry, registryConfigPath, insecure, plainHTTP, preserveUpstream, topicPrefix, rmqConnectionName, sumEngineCronTime, tls, enableHostPolicyDiscovery, splunk, nodeStateRefreshTime, spireEnabled, spireCert, logRotate, parallel, enableHardeningAgent, releaseFile, proxy, deployDiscovery, skipDownload, fromSource)
		if err != nil {
			errConfig := onboard.DumpConfig(vmConfig, configDumpPath)
			if errConfig != nil {
				logger.Warn("Failed to create config dump at %s: %s", configDumpPath, errConfig.Error())
			}

			logger.Error("failed to create cluster config: %s", err.Error())
			return err
		}

		vmConfig.FeederMessageStore = feederMessageStore
		vmConfig.VMAdapterMessageStore = vmAdapterMessageStore
		vmConfig.SumengineMessageStore = sumengineMessageStore
		applyRMQExchangeFlags(vmConfig)
		vmConfig.SummarySchemaVersion = summarySchemaVersion
		if err := vmConfig.ValidateSummarySchema(); err != nil {
			return err
		}
		vmConfig.ForceRecreate = forceRecreate
		vmConfig.EnableIMA = enableIMA

		vmConfig.KaResource = kaResource
		vmConfig.AgentsResource = agentsResource

		if cmd.Flags().Changed("log-rotate") {
			vmConfig.LogRotateMaxSize = logRotate
		}
		if vmConfig.LogRotateMaxSize == "" {
			vmConfig.LogRotateMaxSize = logRotateMaxSize
		}
		vmConfig.LogRotateMaxFile = logRotateMaxFile

		// docker expects the size unit to be in lower case, while systemd
		// expects it to be in upper case.
		vmConfig.LogRotateMaxSize = strings.ToLower(vmConfig.LogRotateMaxSize)
		if vmMode == onboard.VMMode_Systemd {
			vmConfig.LogRotateMaxSize = strings.ToUpper(vmConfig.LogRotateMaxSize)
			vmConfig.CreateSystemdServiceObjects()
		}

		if accessKey != "" {
			cn := topicPrefix
			if clusterName != "" && cn == "" {
				cn = clusterName
			}

			if cn == "" {
				return fmt.Errorf("cluster name is required")
			}

			if joinToken, err = vmConfig.PopulateAccessKeyConfig(tokenURL, accessKey, cn, vmName, tokenEndpoint, "vm", insecure); err != nil {
				return err
			}
		}

		onboardConfig := onboard.InitCPNodeConfig(*vmConfig, joinToken, spireHost, ppsHost, knoxGateway, spireTrustBundle, spireDir, enableLogs)

		defer func() {
			err := onboard.DumpConfig(onboardConfig, configDumpPath)
			if err != nil {
				logger.Warn("Failed to create config dump at %s: %s", configDumpPath, err.Error())
			}
		}()
		err = onboardConfig.CreateBaseTemplateConfig()
		if err != nil {
			logger.Error("failed to create base template config: %s", err.Error())
			return err
		}

		onboardConfig.TCArgs.PoliciesListRefresh = policiesListRefreshTime
		onboardConfig.TCArgs.EnablePoliciesList = policiesListEnabled

		onboardConfig.TCArgs.KubeArmorHealthPort = onboardConfig.KubeArmorHealthPort

		switch vmMode {

		case onboard.VMMode_Systemd:
			err = onboardConfig.InitializeControlPlaneSD()
			if err != nil {
				logger.Error("failed to onboard control plane node: %s", err.Error())
				return err
			}
		case onboard.VMMode_Docker:
			err = onboardConfig.InitializeControlPlane()
			if err != nil {
				logger.Error("failed to onboard control plane node: %s", err.Error())
				return err
			}

		default:
			logger.Error("vm mode: %s invalid, accepted values (docker/systemd)", vmMode)
			return err
		}
		if enableVMScan {
			artifactToken, tokenErr := resolveArtifactToken(authToken, authTokenFile)
			if tokenErr != nil {
				return tokenErr
			}
			err := vmConfig.InitRRAConfig(artifactToken, url, tenantID, clusterID, clusterName, label, schedule, profile, benchmark, registry, registryConfigPath, insecure, plainHTTP, imageVersions.RRAImage, imageVersions.RRAImageTag, releaseVersion, preserveUpstream, true, imageVersions.SpireImage, spireHost, spireDir, knoxGateway)
			if err != nil {
				logger.Error("error initializing RRA config", vmMode)
			}
			err = onboardConfig.InstallRRA()
			if err != nil {
				logger.Error("error installing RRA in %s mode /n", vmMode)
			}
		}

		if err := installOnboardScanners(cmd, &onboardConfig.ClusterConfig); err != nil {
			return err
		}

		logger.PrintSuccess((`VM successfully onboarded!

Now run the below command to onboard any worker nodes.
Please assign appropriate IP address to --cp-node-addr to make sure
that worker nodes can connect to this node`))

		onboardConfig.PrintJoinCommand()
		fmt.Println()
		onboardConfig.PrintRMQSetupScripts()

		return nil
	},
}

func init() {
	// configuration for connecting with accuKnox SaaS
	cpNodeCmd.PersistentFlags().StringVarP(&releaseVersion, "version", "v", "", "agents release version to use")

	cpNodeCmd.PersistentFlags().StringVar(&ppsHost, "pps-host", "", "address of policy-provider-service to connect with for receiving policies")

	cpNodeCmd.PersistentFlags().StringVar(&spireTrustBundle, "spire-trust-bundle-addr", "", "address of spire trust bundle (CA cert for accuknox spire-server)")

	cpNodeCmd.PersistentFlags().BoolVar(&enableLogs, "enable-logs", false, "enable pushing logs from feeder service")

	cpNodeCmd.PersistentFlags().StringVar(&nodeAddr, "cp-node-addr", "", "address of control plane node for generating join command")

	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.RelayServerImage, "kubearmor-relay-server", "", "KubeArmor relay-server image to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.SIAImage, "sia-image", "", "sia image to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.PEAImage, "pea-image", "", "pea image to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.FeederImage, "feeder-image", "", "feeder-service image to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.KubeArmorRelayServerTag, "relayserver-version", "", "relay server version to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.SIAVersionTag, "sia-version", "", "sia version to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.PEAVersionTag, "pea-version", "", "pea version to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.FeederVersionTag, "feeder-version", "", "feeder version to use")

	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.DiscoverImage, "discover-image", "", "discover image to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.DiscoverVersionTag, "discover-version", "", "discover version to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.HardeningAgentImage, "hardening-agent-image", "", "hardening-agent image to use")
	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.HardeningAgentVersionTag, "hardening-agent-version", "", "hardening-agent version to use")

	cpNodeCmd.PersistentFlags().StringVar(&imageVersions.RMQImage, "rmq-image", "", "RabbitMQ image to use")
	cpNodeCmd.PersistentFlags().BoolVar(&deployRMQ, "deploy-rmq", true, "To deploy RabbitMQ")

	// Access Key configurations
	cpNodeCmd.PersistentFlags().StringVar(&accessKey, "access-key", "", "access-key for onboarding")
	cpNodeCmd.PersistentFlags().StringVar(&tokenURL, "access-key-url", "", "access-key-url for onboarding")
	cpNodeCmd.PersistentFlags().StringVar(&tokenEndpoint, "access-key-endpoint", "/access-token/api/v1/process", "access-key-endpoint for onboarding")

	// dev2 config
	cpNodeCmd.PersistentFlags().BoolVar(&enableHostPolicyDiscovery, "enable-host-policy-discovery", false, "to enable host policy auto-discovery")

	cpNodeCmd.PersistentFlags().BoolVar(&enableHardeningAgent, "enable-hardening-agent", false, "to enable hardening agent")

	err := cpNodeCmd.MarkPersistentFlagRequired("pps-host")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	cpNodeCmd.MarkFlagsRequiredTogether("access-key", "access-key-url")

	onboardVMCmd.AddCommand(cpNodeCmd)
}
