package cmd

import (
	"fmt"
	"time"

	"github.com/accuknox/accuknox-cli-v2/pkg/onboard"
	"github.com/accuknox/accuknox-cli-v2/pkg/vmscan"
	"github.com/spf13/cobra"
)

var (
	clusterType    onboard.ClusterType
	vmMode         onboard.VMMode
	tls            onboard.TLS
	splunk         onboard.SplunkConfig
	releaseVersion string

	imagePullPolicy string

	preserveUpstream bool

	visibility       string
	hostVisibility   string
	audit            string
	block            string
	hostAudit        string
	hostBlock        string
	cidr             string
	kubeArmorPolicy  bool
	topicPrefix      string
	secureContainers bool

	alertThrottling bool
	enableIMA       bool
	maxAlertPerSec  int
	throttleSec     int

	skipBTF           bool
	systemMonitorPath string

	// flags for RRA scan
	enableVMScan  bool
	profile       string
	benchmark     string
	schedule      string
	authToken     string
	authTokenFile string
	url           string
	tenantID      string
	clusterName   string
	clusterID     string
	label         string

	// different meaning for both worker node but
	// declared here as common global variables
	rmqAddress string
	nodeAddr   string

	rmqExchanges      = map[string]*onboard.RMQExchangeConfig{}
	rmqConnectionName string

	sumEngineVisibility   string
	sumEngineCronTime     string
	feederMessageStore    bool
	vmAdapterMessageStore bool
	sumengineMessageStore bool
	summarySchemaVersion  string
	nodeStateRefreshTime  int

	joinToken string
	spireHost string
	spireDir  = "/opt/spire-agent/spire-data"

	logRotate        string // deprecated. Use logRotateMaxSize instead.
	logRotateMaxSize string
	logRotateMaxFile int

	parallel int

	releaseFile string

	printInspectOutput bool
	kaResource         onboard.ResourceConfig
	agentsResource     onboard.ResourceConfig

	deployDiscovery bool

	skipDownload  bool
	imageScan     bool
	allImages     bool
	fromSource    string
	forceRecreate bool
)

// onboardVMCmd represents the sub-command to onboard VM clusters
var onboardVMCmd = &cobra.Command{
	Use:   "vm",
	Short: "sub-command for onboarding VM clusters",
	Long:  "sub-command for onboarding VM clusters",
	RunE: func(cmd *cobra.Command, args []string) error {
		err := cmd.Help()
		if err != nil {
			return err
		}
		return nil
	},
}

func init() {
	onboardVMCmd.SetGlobalNormalizationFunc(artifactEndpointFlagAlias)
	// all flags are optional
	// add a mode flag here for systemd or docker
	onboardVMCmd.PersistentFlags().StringVar((*string)(&vmMode), "vm-mode", "", "Mode of installation (systemd/docker)")
	onboardVMCmd.PersistentFlags().BoolVar(&secureContainers, "secure-containers", true, "to monitor containers")

	onboardVMCmd.PersistentFlags().BoolVar(&skipBTF, "skip-btf-check", false, "to install even if BTF is not present")
	onboardVMCmd.PersistentFlags().StringVar(&systemMonitorPath, "system-monitor-path", "", "path to system monitor, must be specified is BTF not present")

	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.VmAdapterTag, "vm-adapter-tag", "", "version tag for vm adapter")
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.KubearmorImage, "kubearmor-image", "", "KubeArmor image to use")
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.KubearmorInitImage, "kubearmor-init-image", "", "KubeArmor init image to use")
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.VmAdapterImage, "kubearmor-vm-adapter-image", "", "KubeArmor vm-adapter image to use")

	onboardVMCmd.PersistentFlags().BoolVarP(&preserveUpstream, "preserve-upstream-repo", "", true, "to keep upstream repo name e.g \"accuknox\" from accuknox/shared-informer-agent")

	onboardVMCmd.PersistentFlags().StringVar(&imagePullPolicy, "image-pull-policy", "always", "image pull policy to use. Either of: missing | never | always")
	onboardVMCmd.PersistentFlags().StringVar(&visibility, "viz", "process,network", "Kubearmor visibility. Possible values: \"none\" or any combo of [process,network,file]")
	onboardVMCmd.PersistentFlags().StringVar(&audit, "audit", "", "Kubearmor container audit posture. Possible values: \"all\" or combo of [file,network,capabilities]")
	onboardVMCmd.PersistentFlags().StringVar(&block, "block", "", "Kubearmor container block posture. Possible values: \"all\" or combo of [file,network,capabilities]")

	// deprecated but kept for backwards compat
	onboardVMCmd.PersistentFlags().StringVar(&hostVisibility, "hostViz", "process,network", "Kubearmor host visibility. Possible values: \"none\" or any combo of [process,network,file,capabilities]")
	onboardVMCmd.PersistentFlags().StringVar(&hostAudit, "hostAudit", "", "Kubearmor host audit posture. Possible values: \"all\" or combo of [file,network,capabilities]")
	onboardVMCmd.PersistentFlags().StringVar(&hostBlock, "hostBlock", "", "Kubearmor host block posture. Possible values: \"all\" or combo of [file,network,capabilities]")

	// earlier flags were not POSIX compliant
	onboardVMCmd.PersistentFlags().StringVar(&hostVisibility, "host-viz", "process,network", "Kubearmor host visibility. Possible values: \"none\" or any combo of [process,network,file,capabilities]")
	onboardVMCmd.PersistentFlags().StringVar(&hostAudit, "host-audit", "", "Kubearmor host audit posture. Possible values: \"all\" or combo of [file,network,capabilities]")
	onboardVMCmd.PersistentFlags().StringVar(&hostBlock, "host-block", "", "Kubearmor host block posture. Possible values: \"all\" or combo of [file,network,capabilities]")

	onboardVMCmd.MarkFlagsMutuallyExclusive("hostViz", "host-viz")
	onboardVMCmd.MarkFlagsMutuallyExclusive("hostAudit", "host-audit")
	onboardVMCmd.MarkFlagsMutuallyExclusive("hostBlock", "host-block")

	onboardVMCmd.PersistentFlags().BoolVarP(&alertThrottling, "alert-throttling", "", true, "to toggle alert-throttling")
	onboardVMCmd.PersistentFlags().BoolVar(&enableIMA, "enable-ima", false, "Enable KubeArmor file integrity IMA hashing (requires KubeArmor v1.6.4 or newer)")
	onboardVMCmd.PersistentFlags().BoolVar(&enableIMA, "enableIMA", false, "Alias for --enable-ima")
	_ = onboardVMCmd.PersistentFlags().MarkHidden("enableIMA")
	onboardVMCmd.PersistentFlags().IntVarP(&maxAlertPerSec, "max-alerts-per-sec", "", 10, "specifies maximum alert rate past which throttling will be triggered")
	onboardVMCmd.PersistentFlags().IntVarP(&throttleSec, "throttle-sec", "", 30, "duration (in seconds) for which subsequent alerts will be dropped once alert throttling comes into action")

	onboardVMCmd.PersistentFlags().StringVar(&rmqAddress, "rmq-address", "", "RabbitMQ address")

	onboardVMCmd.PersistentFlags().StringVar(&cidr, "network-cidr", "172.20.32.0/27", "CIDR for accuknox network")

	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.SumEngineImage, "sumengine-image", "", "summary-engine image to use")
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.SumEngineTag, "sumengine-version", "", "summary-engine version to use")

	onboardVMCmd.PersistentFlags().BoolVar(&feederMessageStore, "feeder-message-store", false, "Enable or disable Feeder message-store via MESSAGE_STORE_ENABLED (requires image support); disabled by default")
	onboardVMCmd.PersistentFlags().BoolVar(&vmAdapterMessageStore, "vm-adapter-message-store", false, "Enable or disable VM-adapter message-store; disabled by default")
	onboardVMCmd.PersistentFlags().BoolVar(&sumengineMessageStore, "sumengine-message-store", false, "Enable or disable summary-engine message-store; disabled by default")
	onboardVMCmd.PersistentFlags().StringVar(&summarySchemaVersion, "summary-schema-version", "v2", "Summary wire format: v2 or v3 (default: v2)")
	onboardVMCmd.PersistentFlags().StringVar(&sumEngineCronTime, "sumengine-cron-time", "15m", "cron time for summary-engine in minutes (default: 15m)")

	onboardVMCmd.PersistentFlags().BoolVar(&tls.Enabled, "tls", false, "enable TLS for rabbitmq connection")
	onboardVMCmd.PersistentFlags().BoolVar(&tls.Generate, "tls-gen", false, "generate TLS certificates for rabbitmq connection (generates CA, Cert, and Key)")
	onboardVMCmd.PersistentFlags().StringVar(&tls.CaPath, "ca-path", "", "path to ca certificate file")

	onboardVMCmd.PersistentFlags().StringVar(&tls.CaCert, "ca-cert", "", "ca certificate in bas64 encoded format to validate tls connection")

	onboardVMCmd.PersistentFlags().StringVar(&topicPrefix, "cp-name", "", "control plane node name to be used as topic prefix")

	onboardVMCmd.PersistentFlags().StringArrayVar(&tls.Organization, "tls-org", []string{"accuknox"}, "Organization for TLS certificates")

	onboardVMCmd.PersistentFlags().StringVar(&tls.CommonName, "tls-cn", "accuknox", "CommonName for TLS certificates")

	onboardVMCmd.PersistentFlags().StringVar(&tls.RMQCredentials, "auth", "", "rabbitmq credentials in base64 encoded key:value format")
	onboardVMCmd.PersistentFlags().StringArrayVar(&tls.DNS, "dns", []string{}, "DNS names for TLS certificates")

	onboardVMCmd.PersistentFlags().StringArrayVar(&tls.IPs, "ips", []string{}, "List of IPs for TLS certificates")

	onboardVMCmd.MarkFlagsMutuallyExclusive("tls-gen", "ca-path")
	onboardVMCmd.PersistentFlags().StringVar(&sumEngineVisibility, "sumengine-viz", "process,network,file", "Events other than these won't be processed by summary engine. Possible values: \"none\" or any combo of [process,network,file]")

	onboardVMCmd.PersistentFlags().StringVar(&logRotate, "log-rotate", "50M", "log rotate file size. Acceptable format similar to journalctl(10K, 200M, 2G, etc). Default: 50M")
	_ = onboardVMCmd.PersistentFlags().MarkDeprecated("log-rotate", "flag is deprecated and will be removed in the future version. Please use --log-rotate-max-size instead.")
	onboardVMCmd.PersistentFlags().StringVar(&logRotateMaxSize, "log-rotate-max-size", "50M", "maximum size of the log before it's rolled. A positive integer plus a modifier representing the unit of measure (K, M, or G). Default: 50M")
	onboardVMCmd.PersistentFlags().IntVar(&logRotateMaxFile, "log-rotate-max-file", 1, "maximum number of log files that can be present. A positive integer. Default: 1")

	// flags for RRA
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.RRAImageTag, "rra-tag", "", "version tag for RRA( rapid risk assessment tool)")
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.RRAImage, "rra-image", "", "RRA(Rapid Risk assessment tool) image to use")
	onboardVMCmd.PersistentFlags().BoolVarP(&enableVMScan, "enable-vmscan", "", false, " Set to true to install RRA along with other kubearmor and accuknox-agents ")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&profile), "profile", "", "ubuntu,rhel")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&benchmark), "benchmark", "", "security benchmark (stig,soc2)")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&schedule), "schedule", "", "cron schedule for selected RRA, image, and native VM scanners (VM/image default: daily)")
	onboardVMCmd.PersistentFlags().StringVarP(&authToken, "auth-token", "t", "", "artifact API token (alias: --token; defaults to OMNI_ARTIFACT_API_TOKEN)")
	onboardVMCmd.PersistentFlags().StringVar(&authTokenFile, "token-file", "", "read artifact API token from a file (aliases: --auth-token-file, --artifact-token-file)")
	onboardVMCmd.MarkFlagsMutuallyExclusive("auth-token", "token-file")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&tenantID), "tenant-id", "", "tenant id of the cluster")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&clusterName), "cluster-name", "", "cluster name")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&clusterID), "cluster-id", "", "cluster id")
	onboardVMCmd.PersistentFlags().StringVar(&url, "url", "", "SaaS/artifact API URL or domain (alias: --artifact-endpoint)")
	onboardVMCmd.PersistentFlags().StringVar((*string)(&label), "label", "", "label")

	// splunk flags
	onboardVMCmd.PersistentFlags().BoolVar(&splunk.Enabled, "splunk", false, "enable Splunk")
	onboardVMCmd.PersistentFlags().StringVar(&splunk.Url, "splunk-url", "", "Splunk url")
	onboardVMCmd.PersistentFlags().StringVar(&splunk.Token, "splunk-token", "", "Splunk token")
	onboardVMCmd.PersistentFlags().StringVar(&splunk.Index, "splunk-index", "", "Splunk index")
	onboardVMCmd.PersistentFlags().StringVar(&splunk.Source, "splunk-source", "", "Splunk source")
	onboardVMCmd.PersistentFlags().StringVar(&splunk.SourceType, "splunk-sourcetype", "", "Splunk sourcetype")
	onboardVMCmd.PersistentFlags().StringVar(&splunk.Certificate, "splunk-cert", "", "Splunk certificate in base64 encoded format")
	onboardVMCmd.PersistentFlags().BoolVar(&splunk.SkipTls, "splunk-skip-tls", false, "Skip tls verification")

	for _, stream := range []string{"summary-v2", "summary-v3", "policy-v1", "policies", "state-event", "alerts", "logs", "annotation", "policies-list"} {
		exchange := &onboard.RMQExchangeConfig{}
		rmqExchanges[stream] = exchange
		onboardVMCmd.PersistentFlags().StringVar(&exchange.Name, stream+"-exchange", "", fmt.Sprintf("RabbitMQ exchange name for %s (empty uses the default)", stream))
		onboardVMCmd.PersistentFlags().StringVar(&exchange.Type, stream+"-exchange-type", "", fmt.Sprintf("RabbitMQ exchange type for %s (empty uses the default)", stream))
	}

	onboardVMCmd.PersistentFlags().StringVar(&rmqConnectionName, "rmq-connection-name", "", "Rabbitmq connection name")

	onboardVMCmd.PersistentFlags().IntVar(&nodeStateRefreshTime, "node-state-refresh-time", 4, "Refresh time for node state (default 4 minutes)")

	onboardVMCmd.PersistentFlags().StringVar(&spireHost, "spire-host", "", "address of spire-host to connect for authenticating with accuknox SaaS")

	onboardVMCmd.PersistentFlags().StringVar(&vmName, "vm-name", "", "vm name for onboarding")

	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.SpireImage, "spire-agent-image", "", "spire-agent image to use")
	onboardVMCmd.PersistentFlags().StringVar(&imageVersions.WaitForItImage, "wait-for-it-image", "", "wait-for-it image to use")

	onboardVMCmd.PersistentFlags().IntVar(&parallel, "parallel", 0, "number of images to pull in parallel (0 for unlimited, 1 for sequential, >1 for limited parallelism)")

	onboardVMCmd.PersistentFlags().StringVar(&knoxGateway, "knox-gateway", "", "address of knox-gateway to connect with for pushing telemetry data")

	onboardVMCmd.PersistentFlags().StringVar(&releaseFile, "release-file", "", "release file containing release versions of accuknox agents")

	onboardVMCmd.PersistentFlags().BoolVar(&printInspectOutput, "print-inspect", false, "print output of inspect command")

	// resource config for agents and kubearmor
	onboardVMCmd.PersistentFlags().Int64Var(&kaResource.CPUQuota, "kubearmor.cpu-quota", 5, "cpu quota for kubearmor in percentage. eg: 5")
	onboardVMCmd.PersistentFlags().Int64Var(&kaResource.MemoryMax, "kubearmor.memory-max", 300, "memory max for kubearmor in MB. eg: 300")
	onboardVMCmd.PersistentFlags().Int64Var(&kaResource.MemoryHigh, "kubearmor.memory-high", 240, "memory quota for kubearmor in MB. eg: 240")

	onboardVMCmd.PersistentFlags().Int64Var(&agentsResource.CPUQuota, "agents.cpu-quota", 5, "cpu quota for agents in percentage. eg: 5")
	onboardVMCmd.PersistentFlags().Int64Var(&agentsResource.MemoryMax, "agents.memory-max", 100, "memory max for agents in MB. eg: 100")
	onboardVMCmd.PersistentFlags().Int64Var(&agentsResource.MemoryHigh, "agents.memory-high", 80, "memory quota for agents in MB. eg: 80")

	onboardVMCmd.PersistentFlags().BoolVar(&proxy.Enabled, "proxy", false, "bypass spire and use proxy")

	onboardVMCmd.PersistentFlags().StringVar(&proxy.Address, "proxy-address", "", "proxy address")
	onboardVMCmd.PersistentFlags().StringVar(&proxy.SaaSAddr, "proxy-addr-saas", "", "saas proxy address")

	onboardVMCmd.PersistentFlags().StringArrayVar(&proxy.ExtraArgs, "proxy-args", []string{}, "extra env variables for proxy")

	onboardVMCmd.PersistentFlags().BoolVar(&deployDiscovery, "deploy-discover", false, "deploy auto-discover policy agent")

	onboardVMCmd.PersistentFlags().BoolVar(&skipDownload, "no-download", false, "skip downloading images or binaries")

	onboardVMCmd.PersistentFlags().StringVar(&fromSource, "from-source", "", "use agents from url or local path")

	// Optional scanners for control-plane and worker node onboarding
	onboardVMCmd.PersistentFlags().BoolVar(&enableOmniVMScan, "enable-vm-scan", false, "install Omni VM vulnerability scanner (scheduled native agent)")
	onboardVMCmd.PersistentFlags().BoolVar(&onboardVMScanUseScript, "use-script", false, "use the external Omni installer when --enable-vm-scan is enabled")
	onboardVMCmd.PersistentFlags().BoolVar(&onboardVMScanSkipSchedule, "vm-scan-skip-schedule", false, "ignore --schedule for the VM scanner and use its daily default; RRA and image scanners keep --schedule")
	onboardVMCmd.PersistentFlags().BoolVar(&imageScan, "enable-image-scan", false, "deploy container image scanner")
	onboardVMCmd.PersistentFlags().StringVar(&onboardVMScannerOptions.ScriptURL, "vm-scan-script-url", vmscan.InstallerURL, "Omni installer URL")
	onboardVMCmd.PersistentFlags().StringVar(&onboardVMScannerOptions.ScriptPath, "vm-scan-script-path", "", "local Omni installer file (requires --use-script)")
	onboardVMCmd.PersistentFlags().StringVar(&onboardVMScannerOptions.BinaryURL, "vm-scan-binary-url", "", "Omni binary URL for an internal mirror")
	onboardVMCmd.PersistentFlags().StringVar(&onboardVMScannerOptions.InstallDir, "vm-scan-install-dir", "/usr/local/bin", "Omni installation directory containing the pre-provisioned omni binary when offline")
	onboardVMCmd.PersistentFlags().StringVar(&onboardVMScannerOptions.DBDirectory, "vm-scan-db-directory", "/var/lib/accuknox-omni", "Omni vulnerability database directory")
	onboardVMCmd.PersistentFlags().DurationVar(&onboardVMScannerOptions.UploadTimeout, "vm-scan-upload-timeout", vmscan.DefaultUploadTimeout, "maximum VM scanner artifact upload time including retries (native scanning only)")
	onboardVMCmd.PersistentFlags().BoolVar(&onboardVMScannerOptions.Offline, "vm-scan-offline", false, "disable VM scanner downloads; requires local databases, plus installer and binary with --use-script")
	onboardVMCmd.MarkFlagsMutuallyExclusive("vm-scan-script-url", "vm-scan-script-path")

	// Enable image scanning
	onboardVMCmd.PersistentFlags().BoolVar(&imageScan, "image-scan", false, "deploy container image scanner")
	onboardVMCmd.PersistentFlags().BoolVar(&allImages, "all-image", false, "if flag set, all the images in the VM will be scanned")

	onboardVMCmd.PersistentFlags().BoolVar(&tls.RMQEnabled, "rmq", false, "enable rabbitmq based connection instead of gRPC")

	onboardVMCmd.PersistentFlags().BoolVar(&forceRecreate, "force-recreate", false, "force recreate docker containers when re-onboarding")

	onboardVMCmd.PersistentFlags().BoolVar(&policiesListEnabled, "enable-policies-list", true, "enable policies list")
	onboardVMCmd.PersistentFlags().DurationVar(&policiesListRefreshTime, "policies-list-refresh-time", 5*time.Minute, "policies list refresh time")

	onboardCmd.AddCommand(onboardVMCmd)
}

// Preserve existing overrides when the corresponding CLI flag is omitted.
func applyRMQExchangeFlags(cc *onboard.ClusterConfig) {
	for stream, exchange := range rmqExchanges {
		if exchange.Name == "" && exchange.Type == "" {
			continue
		}
		if cc.RMQExchanges == nil {
			cc.RMQExchanges = make(map[string]onboard.RMQExchangeConfig)
		}
		value := cc.RMQExchanges[stream]
		if exchange.Name != "" {
			value.Name = exchange.Name
		}
		if exchange.Type != "" {
			value.Type = exchange.Type
		}
		cc.RMQExchanges[stream] = value
	}
}
