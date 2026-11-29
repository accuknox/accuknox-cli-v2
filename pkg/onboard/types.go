package onboard

import (
	"errors"
	"time"

	"oras.land/oras-go/v2/registry/remote/auth"
)

type (
	ClusterType string
	VMMode      string
)

const (
	ClusterType_VM  ClusterType = "vm"
	ClusterType_ECS ClusterType = "ecs"

	VMMode_Docker  VMMode = "docker"
	VMMode_Systemd VMMode = "systemd"
)

var (
	ClusterTypeValues = map[string]ClusterType{
		"vm":  ClusterType_VM,
		"ecs": ClusterType_ECS,
	}

	ClusterTypeKeys = map[ClusterType]string{
		ClusterType_VM:  "vm",
		ClusterType_ECS: "ecs",
	}
)

type NodeType string

const (
	NodeType_ControlPlane NodeType = "control-plane"
	NodeType_WorkerNode   NodeType = "worker-node"
)

var NodeTypeValues = map[string]NodeType{
	"control-plane": NodeType_ControlPlane,
	"worker-node":   NodeType_WorkerNode,
}

type ImagePullPolicy string

const (
	ImagePullPolicy_Always       ImagePullPolicy = "always"
	ImagePullPolicy_Never        ImagePullPolicy = "never"
	ImagePullPolicy_IfNotPresent ImagePullPolicy = "missing"
)

type ClusterConfig struct {
	DefaultConfigPath  string `json:"default_config_path,omitempty"`
	UserConfigPath     string `json:"user_config_path,omitempty"`
	RegistryConfigPath string `json:"registry_config_path,omitempty"`

	ClusterType      ClusterType `json:"cluster_type,omitempty"`
	KubeArmorVersion string      `json:"kubearmor_version,omitempty"`
	AgentsVersion    string      `json:"agents_version,omitempty"`

	KubeArmorImage            string `json:"kubearmor_image,omitempty"`
	KubeArmorInitImage        string `json:"kubearmor_init_image,omitempty"`
	KubeArmorVMAdapterImage   string `json:"kubearmor_vm_adapter_image,omitempty"`
	KubeArmorRelayServerImage string `json:"kubearmor_relay_server_image,omitempty"`
	SPIREAgentImage           string `json:"spire_agent_image,omitempty"`
	WaitForItImage            string `json:"wait_for_it_image,omitempty"`
	SIAImage                  string `json:"sia_image,omitempty"`
	PEAImage                  string `json:"pea_image,omitempty"`
	FeederImage               string `json:"feeder_image,omitempty"`
	RMQImage                  string `json:"rmq_image,omitempty"`
	DiscoverImage             string `json:"discover_image,omitempty"`
	SumEngineImage            string `json:"sumengine_image,omitempty"`
	HardeningAgentImage       string `json:"hardening_agent_image,omitempty"`
	RRAImage                  string `json:"rra_image,omitempty"`

	CPNodeAddr string `json:"cp_node_addr,omitempty"`

	WorkerNode bool `json:"worker_node,omitempty"`
	DryRun     bool `json:"dry_run,omitempty"`
	DeployRMQ  bool `json:"deploy_rmq,omitempty"`

	ImagePullPolicy ImagePullPolicy `json:"image_pull_policy,omitempty"`

	// KubeArmor config
	Visibility                string `json:"visibility,omitempty"`
	HostVisibility            string `json:"host_visibility,omitempty"`
	DefaultFilePosture        string `json:"default_file_posture,omitempty"`
	DefaultNetworkPosture     string `json:"default_network_posture,omitempty"`
	DefaultCapPosture         string `json:"default_cap_posture,omitempty"`
	DefaultHostFilePosture    string `json:"default_host_file_posture,omitempty"`
	DefaultHostNetworkPosture string `json:"default_host_network_posture,omitempty"`
	DefaultHostCapPosture     string `json:"default_host_cap_posture,omitempty"`
	AlertThrottling           bool   `json:"alert_throttling,omitempty"`
	EnableIMA                 bool   `json:"enable_ima,omitempty"`
	MaxAlertsPerSec           int    `json:"max_alerts_per_sec,omitempty"`
	ThrottleSec               int    `json:"throttle_sec,omitempty"`

	// summary engine config
	ProcessOperation bool `json:"process_operation,omitempty"`
	FileOperation    bool `json:"file_operation,omitempty"`
	NetworkOperation bool `json:"network_operation,omitempty"`

	// Message stores are disabled unless explicitly enabled.
	FeederMessageStore    bool          `json:"feeder_message_store,omitempty"`
	VMAdapterMessageStore bool          `json:"vm_adapter_message_store,omitempty"`
	SumengineMessageStore bool          `json:"sumengine_message_store,omitempty"`
	SummarySchemaVersion  string        `json:"summary_schema_version,omitempty"`
	SumEngineCronTime     time.Duration `json:"sumengine_cron_time,omitempty"`

	CIDR string `json:"cidr,omitempty"`

	TemplateFuncs map[string]any `json:"-"`

	// internal
	composeCmd     string
	composeVersion string

	// kubearmor systemd configs
	Mode VMMode `json:"mode,omitempty"`

	// container security
	SecureContainers bool `json:"secure_containers,omitempty"`
	// host policy discovery
	EnableHostPolicyDiscovery bool `json:"enable_host_policy_discovery,omitempty"`

	EnableHardeningAgent bool `json:"enable_hardening_agent,omitempty"`

	SkipBTFCheck      bool   `json:"skip_btf_check,omitempty"`
	SystemMonitorPath string `json:"system_monitor_path,omitempty"`

	SystemdServiceObjects []SystemdServiceObject `json:"-"`
	DeploySumengine       bool                   `json:"deploy_sumengine,omitempty"`
	RMQServer             string                 `json:"rmq_server,omitempty"`

	// Risk assessment scanning
	EnableVMScan    bool      `json:"enable_vmscan,omitempty"`
	RRAConfigObject RRAConfig `json:"-"`

	PlainHTTP   bool         `json:"plain_http,omitempty"`
	InsecureTLS bool         `json:"insecure_tls,omitempty"`
	ORASClient  *auth.Client `json:"-"`

	// tls configs
	CaCert         string `json:"ca_cert,omitempty"`
	RMQCredentials string `json:"rmq_credentials,omitempty"`

	RMQTopicPrefix    string                       `json:"rmq_topic_prefix,omitempty"`
	RMQConnectionName string                       `json:"rmq_connection_name,omitempty"`
	RMQExchanges      map[string]RMQExchangeConfig `json:"rmq_exchanges,omitempty"`

	Tls                  TLS          `json:"tls,omitempty"`
	Splunk               SplunkConfig `json:"splunk,omitempty"`
	NodeStateRefreshTime int          `json:"node_state_refresh_time,omitempty"`

	SpireEnabled bool   `json:"spire_enabled,omitempty"`
	SpireCert    bool   `json:"spire_cert,omitempty"`
	JoinToken    string `json:"join_token,omitempty"`

	LogRotateTemplateString string `json:"-"`
	LogRotateMaxSize        string `json:"log_rotate_max_size,omitempty"`
	LogRotateMaxFile        int    `json:"log_rotate_max_file,omitempty"`

	AccessKey AccessKey `json:"access_key"`
	Parallel  int       `json:"parallel,omitempty"`

	AdditionalArgs map[string]any `json:"additional_args,omitempty"`

	KaResource     ResourceConfig `json:"kubearmor_resource,omitempty"`
	AgentsResource ResourceConfig `json:"agents_resource,omitempty"`

	Proxy Proxy `json:"proxy,omitempty"`

	DeployDiscover bool `json:"deploy_discover,omitempty"`
	SkipDownload   bool `json:"skip_download,omitempty"`

	FromSource        string          `json:"from_source,omitempty"`
	ImageScanConfig   ImageScanConfig `json:"imagescan_config,omitempty"`
	DeployImagescan   bool            `json:"deploy_imagescan,omitempty"`
	AgentsVersionFile string          `json:"agents_version_file,omitempty"`
	ForceRecreate     bool            `json:"force_recreate,omitempty"`

	KubeArmorHealthPort int64 `json:"kubearmor_health_port,omitempty"`
}

// RMQExchangeConfig overrides exchange settings for a single message stream.
// Empty fields retain the default exchange name or type.
type RMQExchangeConfig struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type,omitempty"`
}

type ImageScanConfig struct {
	tenantID    string
	clusterName string
	clusterID   string
	authToken   string
	schedule    string
	url         string
	label       string
	allImages   bool
}

type AccessKey struct {
	Mode        string `hcl:"mode"`
	Key         string `hcl:"key"`
	Url         string `hcl:"url"`
	ClusterName string `hcl:"cluster_name"`
	NodeName    string `hcl:"node_name"`
	Endpoint    string `hcl:"endpoint"`
	Insecure    bool   `hcl:"insecure"`
}

type InitConfig struct {
	// basic
	ClusterConfig  `json:"cluster_config,omitempty"`
	JoinToken      string `json:"join_token,omitempty"`
	SpireHost      string `json:"spire_host,omitempty"`
	PPSHost        string `json:"pps_host,omitempty"`
	KnoxGateway    string `json:"knox_gateway,omitempty"`
	SpireSecretDir string `json:"spire_secret_dir,omitempty"`

	// advanced
	SpireTrustBundleURL string `json:"spire_trust_bundle_url,omitempty"`
	EnableLogs          bool   `json:"enable_logs,omitempty"`

	// internal
	TCArgs      TemplateConfigArgs `json:"tc_args,omitempty"`
	rmqSetupDir string
}

type JoinConfig struct {
	ClusterConfig   `json:"cluster_config,omitempty"`
	KubeArmorAddr   string `json:"kubearmor_addr,omitempty"`
	RelayServerAddr string `json:"relay_server_addr,omitempty"`
	SIAAddr         string `json:"sia_addr,omitempty"`
	PEAAddr         string `json:"pea_addr,omitempty"`
	HardenAddr      string `json:"harden_addr,omitempty"`

	JoinToken           string `json:"join_token,omitempty"`
	SpireHost           string `json:"spire_host,omitempty"`
	SpireTrustBundleURL string `json:"spire_trust_bundle_url,omitempty"`
	SpireSecretDir      string `json:"spire_secret_dir,omitempty"`

	// internal
	TCArgs TemplateConfigArgs `json:"tc_args,omitempty"`
}

type TemplateConfigArgs struct {
	ReleaseVersion string `json:"release_version,omitempty"`

	// kubearmor configuration
	KubeArmorImage            string `json:"kubearmor_image,omitempty"`
	KubeArmorInitImage        string `json:"kubearmor_init_image,omitempty"`
	KubeArmorVMAdapterImage   string `json:"kubearmor_vm_adapter_image,omitempty"`
	KubeArmorRelayServerImage string `json:"kubearmor_relay_server_image,omitempty"`

	KubeArmorVisibility     string `json:"kubearmor_visibility,omitempty"`
	KubeArmorHostVisibility string `json:"kubearmor_host_visibility,omitempty"`

	KubeArmorFilePosture    string `json:"kubearmor_file_posture,omitempty"`
	KubeArmorNetworkPosture string `json:"kubearmor_network_posture,omitempty"`
	KubeArmorCapPosture     string `json:"kubearmor_cap_posture,omitempty"`

	KubeArmorHostFilePosture    string `json:"kubearmor_host_file_posture,omitempty"`
	KubeArmorHostNetworkPosture string `json:"kubearmor_host_network_posture,omitempty"`
	KubeArmorHostCapPosture     string `json:"kubearmor_host_cap_posture,omitempty"`

	KubeArmorAlertThrottling bool `json:"kubearmor_alert_throttling,omitempty"`
	KubeArmorEnableIMA       bool `json:"kubearmor_enable_ima,omitempty"`
	KubeArmorMaxAlertsPerSec int  `json:"kubearmor_max_alerts_per_sec,omitempty"`
	KubeArmorThrottleSec     int  `json:"kubearmor_throttle_sec,omitempty"`

	SPIREAgentImage string `json:"spire_agent_image,omitempty"`
	WaitForItImage  string `json:"wait_for_it_image,omitempty"`

	SIAImage            string `json:"sia_image,omitempty"`
	PEAImage            string `json:"pea_image,omitempty"`
	FeederImage         string `json:"feeder_image,omitempty"`
	RMQImage            string `json:"rmq_image,omitempty"`
	DiscoverImage       string `json:"discover_image,omitempty"`
	SumEngineImage      string `json:"sumengine_image,omitempty"`
	HardeningAgentImage string `json:"hardening_agent_image,omitempty"`

	DiscoverRules   string `json:"discover_rules,omitempty"`
	ImagePullPolicy string `json:"image_pull_policy,omitempty"`

	KubeArmorAddr string `json:"kubearmor_addr,omitempty"`
	KubeArmorPort string `json:"kubearmor_port,omitempty"`
	Hostname      string `json:"hostname,omitempty"`

	// vm-adapter configuration
	KubeArmorURL   string `json:"kubearmor_url,omitempty"`
	RelayServerURL string `json:"relay_server_url,omitempty"`
	SIAAddr        string `json:"sia_addr,omitempty"`
	PEAAddr        string `json:"pea_addr,omitempty"`
	HardenAddr     string `json:"harden_addr,omitempty"`
	RMQAddr        string `json:"rmq_addr,omitempty"`

	WorkerNode bool `json:"worker_node,omitempty"`
	DeployRMQ  bool `json:"deploy_rmq,omitempty"`

	VmMode VMMode `json:"vm_mode,omitempty"`

	// generic agent configuration
	ConfigPath string `json:"config_path,omitempty"`

	// feeder service configuration
	RelayServerAddr string `json:"relay_server_addr,omitempty"`
	RelayServerPort string `json:"relay_server_port,omitempty"`
	EnableLogs      bool   `json:"enable_logs,omitempty"`

	// policy-enforcement-agent config
	PPSHost string `json:"pps_host,omitempty"`

	// spire agent
	JoinToken           string `json:"join_token,omitempty"`
	SpireHostAddr       string `json:"spire_host_addr,omitempty"`
	SpireHostPort       string `json:"spire_host_port,omitempty"`
	SpireTrustBundleURL string `json:"spire_trust_bundle_url,omitempty"`
	SpireSecretDir      string `json:"spire_secret_dir,omitempty"`

	// docker config
	NetworkCIDR string `json:"network_cidr,omitempty"`

	// docker resource limits
	KubeArmorCPUs      string `json:"kubearmor_cpus,omitempty"`
	KubeArmorMemoryMax string `json:"kubearmor_memory_max,omitempty"`
	AgentsCPUs         string `json:"agents_cpus,omitempty"`
	AgentsMemoryMax    string `json:"agents_memory_max,omitempty"`

	// docker logging
	DockerLogDriver        string `json:"docker_log_driver,omitempty"`
	DockerLogRotateMaxSize string `json:"docker_log_rotate_max_size,omitempty"`
	DockerLogRotateMaxFile string `json:"docker_log_rotate_max_file,omitempty"`
	DockerComposeVersion   string `json:"docker_compose_version,omitempty"`

	// kmux config paths for agents
	PoliciesKmuxConfig   string `json:"policies_kmux_config,omitempty"`
	StateKmuxConfig      string `json:"state_kmux_config,omitempty"`
	AlertsKmuxConfig     string `json:"alerts_kmux_config,omitempty"`
	LogsKmuxConfig       string `json:"logs_kmux_config,omitempty"`
	KmuxConfigPath       string `json:"kmux_config_path,omitempty"`
	PolicyKmuxConfig     string `json:"policy_kmux_config,omitempty"`
	SummaryKmuxConfig    string `json:"summary_kmux_config,omitempty"`
	AnnotationKmuxConfig string `json:"annotation_kmux_config,omitempty"`

	PoliciesListKmuxConfig string        `json:"policies_list_kmux_config,omitempty"`
	EnablePoliciesList     bool          `json:"enable_policies_list,omitempty"`
	PoliciesListRefresh    time.Duration `json:"policies_list_refresh,omitempty"`

	// container security
	SecureContainers bool `json:"secure_containers,omitempty"`
	// host policy discovery
	EnableHostPolicyDiscovery bool `json:"enable_host_policy_discovery,omitempty"`

	EnableHardeningAgent bool `json:"enable_hardening_agent,omitempty"`

	// summary engine configuration
	ProcessOperation bool `json:"process_operation,omitempty"`
	FileOperation    bool `json:"file_operation,omitempty"`
	NetworkOperation bool `json:"network_operation,omitempty"`

	RMQTlsPort      string `json:"rmq_tls_port,omitempty"`
	RMQPasswordHash string `json:"rmq_password_hash,omitempty"`
	RMQUsername     string `json:"rmq_username,omitempty"`
	RMQPassword     string `json:"rmq_password,omitempty"`
	RMQServer       string `json:"rmq_server,omitempty"`
	RMQTopicPrefix  string `json:"rmq_topic_prefix,omitempty"`

	TlsEnabled  bool   `json:"tls_enabled,omitempty"`
	TlsCertFile string `json:"tls_cert_file,omitempty"`

	// topic config
	PoliciesTopic          string `json:"policies_topic,omitempty"`
	StateEventTopic        string `json:"state_event_topic,omitempty"`
	LogsTopic              string `json:"logs_topic,omitempty"`
	AlertsTopic            string `json:"alerts_topic,omitempty"`
	PolicyV1Topic          string `json:"policyv1_topic,omitempty"`
	SummaryTopic           string `json:"summary_topic,omitempty"`
	DiscoveryEngineVersion string `json:"discovery_engine_version,omitempty"`
	SummaryV2Topic         string `json:"summaryv2_topic,omitempty"`
	AnnotationTopic        string `json:"annotation_topic,omitempty"`
	PoliciesListTopic      string `json:"policies_list_topic,omitempty"`

	// rra configs
	RRAConfigObject RRAConfig `json:"-"`

	// splunk config
	SplunkConfigObject SplunkConfig `json:"-"`

	// Message stores are disabled unless explicitly enabled.
	FeederMessageStore    bool          `json:"feeder_message_store,omitempty"`
	VMAdapterMessageStore bool          `json:"vm_adapter_message_store,omitempty"`
	SumengineMessageStore bool          `json:"sumengine_message_store,omitempty"`
	SummarySchemaVersion  string        `json:"summary_schema_version,omitempty"`
	SumEngineCronTime     time.Duration `json:"sumengine_cron_time,omitempty"`

	NodeStateRefreshTime int `json:"node_state_refresh_time,omitempty"`

	SpireEnabled bool `json:"spire_enabled,omitempty"`
	SpireCert    bool `json:"spire_cert,omitempty"`

	AccessKey AccessKey `json:"access_key,omitempty"`

	ProxyEnabled   bool     `json:"proxy_enabled,omitempty"`
	ProxyAddress   string   `json:"proxy_address,omitempty"`
	ProxySaaSAddr  string   `json:"proxy_saas_addr,omitempty"`
	ProxyExtraArgs []string `json:"proxy_extra_env,omitempty"`

	DeployDiscover    bool   `json:"deploy_discover,omitempty"`
	AgentsVersionFile string `json:"agents_version_file,omitempty"`
	RMQEnabled        bool   `json:"rmq_enabled,omitempty"`

	KubeArmorHealthPort int64 `json:"kubearmor_health_port,omitempty"`
}

type KmuxConfigTemplateArgs struct {
	InsecureTLS     bool   `json:"insecure_tls,omitempty"`
	ReleaseVersion  string `json:"release_version,omitempty"`
	StreamName      string `json:"stream_name,omitempty"`
	ServerURL       string `json:"server_url,omitempty"`
	RMQServer       string `json:"rmq_server,omitempty"`
	RMQUsername     string `json:"rmq_username,omitempty"`
	RMQPassword     string `json:"rmq_password,omitempty"`
	TlsEnabled      bool   `json:"tls_enabled,omitempty"`
	TlsCertFile     string `json:"tls_cert_file,omitempty"`
	ConsumerTag     string `json:"consumer_tag,omitempty"`
	ExchangeType    string `json:"exchange_type,omitempty"`
	ExchangeName    string `json:"exchange_name,omitempty"`
	QueueName       string `json:"queue_name,omitempty"`
	QueueDurability bool   `json:"queue_durability,omitempty"`
	ConnectionName  string `json:"connection_name,omitempty"`
	UseCaFile       bool   `json:"use_ca_file,omitempty"`
	ProxyEnabled    bool   `json:"proxy_enabled,omitempty"`
	ProxyAddress    string `json:"proxy_address,omitempty"`
	RMQEnabled      bool   `json:"rmq_enabled,omitempty"`
}

type TokenResponse struct {
	// if success join_token and message will be populated
	JoinToken string `json:"join_token"`
	Message   string `json:"message"`

	// if failure error_code and error_message will be populated
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
}

type SystemdServiceObject struct {
	// generic
	AgentName   string
	PackageName string
	ServiceName string

	AgentDir                string
	ConfigFilePath          string
	ServiceTemplateString   string
	TimerTemplateString     string
	ConfigTemplateString    string
	EnvironmentFileTemplate string

	// TODO: Package instead of just tag
	AgentImage string
	// AgentPackage string
	InstallOnWorkerNode bool

	KmuxConfigPath           string
	KmuxConfigTemplateString string
	KmuxConfigFileName       string

	// map of file name and path
	ExtraFilePathSrc  map[string]string
	ExtraFilePathDest map[string]string

	LogRotateMaxFileSize string
	LogRotateMaxFile     int
}

type RRAConfig struct {
	Hostname      string
	RRAImage      string
	EnableVMScan  bool
	ArtifactToken string
	Url           string
	TenantID      string
	ClusterName   string
	ClusterID     string
	Label         string
	Schedule      string
	Benchmark     string
	Profile       string

	// Spire configs
	SpireSecretDir string
	GatewayServer  string

	// docker logging
	DockerLogDriver        string
	DockerLogRotateMaxSize string
	DockerLogRotateMaxFile string
}

var ErrInvalidToken = errors.New("invalid JWT format")

const AccessKeyEndpoint = "/access-token/api/v1/process"

type TLS struct {
	CaPath         string   `json:"ca_path,omitempty"`
	Generate       bool     `json:"generate,omitempty"`
	Enabled        bool     `json:"enabled,omitempty"`
	CaCert         string   `json:"ca_cert,omitempty"`
	RMQCredentials string   `json:"rmq_credentials,omitempty"`
	Organization   []string `json:"organization,omitempty"`
	CommonName     string   `json:"common_name,omitempty"`
	IPs            []string `json:"ips,omitempty"`
	DNS            []string `json:"dns,omitempty"`
	RMQEnabled     bool
}

type SplunkConfig struct {
	Enabled     bool
	Url         string
	Token       string
	Source      string
	SourceType  string
	Index       string
	Certificate string
	SkipTls     bool
}

type ResourceConfig struct {
	CPUQuota   int64
	MemoryMax  int64
	MemoryHigh int64
}

type ImageVersions struct {
	KubearmorImage           string `json:"KubearmorImage,omitempty"`
	KubearmorVersion         string `json:"KubearmorVersion,omitempty"`
	KubearmorInitImage       string `json:"KubearmorInitImage,omitempty"`
	VmAdapterImage           string `json:"VmAdapterImage,omitempty"`
	VmAdapterTag             string `json:"VmAdapterTag,omitempty"`
	RelayServerImage         string `json:"RelayServerImage,omitempty"`
	KubeArmorRelayServerTag  string `json:"KubeArmorRelayServerTag,omitempty"`
	SIAImage                 string `json:"SIAImage,omitempty"`
	SIAVersionTag            string `json:"SIAVersionTag,omitempty"`
	PEAImage                 string `json:"PEAImage,omitempty"`
	PEAVersionTag            string `json:"PEAVersionTag,omitempty"`
	FeederImage              string `json:"FeederImage,omitempty"`
	FeederVersionTag         string `json:"FeederVersionTag,omitempty"`
	WaitForItImage           string `json:"WaitForItImage,omitempty"`
	DiscoverImage            string `json:"DiscoverImage,omitempty"`
	DiscoverVersionTag       string `json:"DiscoverVersionTag,omitempty"`
	SumEngineImage           string `json:"SumEngineImage,omitempty"`
	SumEngineTag             string `json:"SumEngineTag,omitempty"`
	HardeningAgentImage      string `json:"HardeningAgentImage,omitempty"`
	HardeningAgentVersionTag string `json:"HardeningAgentVersionTag,omitempty"`
	RMQImage                 string `json:"RMQImage,omitempty"`
	SpireImage               string `json:"SpireImage,omitempty"`
	RRAImage                 string `json:"RRAImage,omitempty"`
	RRAImageTag              string `json:"RRAImageTag,omitempty"`
}
