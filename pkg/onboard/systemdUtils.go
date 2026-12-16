package onboard

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Masterminds/sprig"
	cm "github.com/accuknox/accuknox-cli-v2/pkg/common"
	"github.com/accuknox/accuknox-cli-v2/pkg/logger"
	"github.com/coreos/go-systemd/v22/dbus"
	godbus "github.com/godbus/dbus/v5"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"golang.org/x/mod/semver"
	"oras.land/oras-go/v2"
	"oras.land/oras-go/v2/content"
	"oras.land/oras-go/v2/content/file"
	"oras.land/oras-go/v2/registry/remote"
)

var (
	workerNodeAgents = []string{cm.KubeArmor, cm.VMAdapter, cm.SummaryEngine}
	cpNodeAgents     = []string{cm.SpireAgent, cm.SIAAgent, cm.PEAAgent, cm.FeederService, cm.SummaryEngine, cm.DiscoverAgent, cm.HardeningAgent}
)

// while extracting only files with these
// prefixes will be extracted
var allowedPrefixes = []string{
	"opt/",
	"usr/local/",
}

func (cc *ClusterConfig) CreateSystemdServiceObjects() {
	systemdObjects := []SystemdServiceObject{
		{
			AgentName:             cm.KubeArmor,
			PackageName:           cm.KubeArmor,
			ServiceName:           cm.KubeArmor + ".service",
			AgentDir:              cm.KAconfigPath,
			ConfigFilePath:        "kubearmor.yaml",
			ServiceTemplateString: kubearmorServiceFile,
			ConfigTemplateString:  kubeArmorConfig,
			AgentImage:            cc.KubeArmorImage,
			ExtraFilePathSrc: map[string]string{
				"system_monitor.bpf.o": cc.SystemMonitorPath,
			},
			ExtraFilePathDest: map[string]string{
				"system_monitor.bpf.o": cm.KASystemMonitorPath,
			},
			LogRotateMaxFileSize: cc.LogRotateMaxSize,
			LogRotateMaxFile:     cc.LogRotateMaxFile,
		},
		{
			AgentName:             cm.RelayServer,
			PackageName:           cm.RelayServer,
			ServiceName:           cm.RelayServer + ".service",
			AgentDir:              cm.RelayServerConfigPath,
			ServiceTemplateString: relayServerServiceFile,
			AgentImage:            cc.KubeArmorRelayServerImage,
			LogRotateMaxFileSize:  cc.LogRotateMaxSize,
			LogRotateMaxFile:      cc.LogRotateMaxFile,
		},
		{
			AgentName:             cm.SpireAgent,
			PackageName:           cm.SpireAgent,
			ServiceName:           cm.SpireAgent + ".service",
			AgentDir:              cm.SpireConfigPath,
			ServiceTemplateString: spireAgentFile,
			ConfigFilePath:        "conf/agent/agent.conf",
			ConfigTemplateString:  spireAgentConfig,
			AgentImage:            cc.SPIREAgentImage,
			LogRotateMaxFileSize:  cc.LogRotateMaxSize,
			LogRotateMaxFile:      cc.LogRotateMaxFile,
		},
		{
			AgentName:                cm.PEAAgent,
			PackageName:              cm.PEAAgent,
			ServiceName:              cm.PEAAgent + ".service",
			AgentDir:                 cm.PEAconfigPath,
			ConfigFilePath:           "conf/application.yaml",
			ServiceTemplateString:    peaServiceFile,
			ConfigTemplateString:     peaConfig,
			KmuxConfigPath:           filepath.Join(cm.PEAconfigPath, cm.KmuxConfigFileName),
			KmuxConfigTemplateString: kmuxConfig,
			KmuxConfigFileName:       cm.KmuxConfigFileName,
			AgentImage:               cc.PEAImage,
			LogRotateMaxFileSize:     cc.LogRotateMaxSize,
			LogRotateMaxFile:         cc.LogRotateMaxFile,
		},
		{
			AgentName:                cm.FeederService,
			PackageName:              cm.FeederService,
			ServiceName:              cm.FeederService + ".service",
			AgentDir:                 cm.FSconfigPath,
			ConfigFilePath:           "conf/env",
			ServiceTemplateString:    feederServiceFile,
			ConfigTemplateString:     fsEnvVal,
			KmuxConfigPath:           filepath.Join(cm.FSconfigPath, cm.KmuxConfigFileName),
			KmuxConfigTemplateString: kmuxConfig,
			KmuxConfigFileName:       cm.KmuxConfigFileName,
			AgentImage:               cc.FeederImage,
			LogRotateMaxFileSize:     cc.LogRotateMaxSize,
			LogRotateMaxFile:         cc.LogRotateMaxFile,
		},
		{
			AgentName:                cm.SummaryEngine,
			PackageName:              cm.SummaryEngine,
			ServiceName:              cm.SummaryEngine + ".service",
			AgentDir:                 cm.SumEngineConfigPath,
			ConfigFilePath:           "conf/config.yaml",
			ServiceTemplateString:    sumEngineFile,
			ConfigTemplateString:     sumEngineConfig,
			AgentImage:               cc.SumEngineImage,
			KmuxConfigPath:           filepath.Join(cm.SumEngineConfigPath, cm.KmuxConfigFileName),
			KmuxConfigTemplateString: kmuxConfig,
			KmuxConfigFileName:       cm.KmuxConfigFileName,
			LogRotateMaxFileSize:     cc.LogRotateMaxSize,
			LogRotateMaxFile:         cc.LogRotateMaxFile,
		},
		{
			AgentName:                cm.DiscoverAgent,
			PackageName:              cm.DiscoverAgent,
			ServiceName:              cm.DiscoverAgent + ".service",
			AgentDir:                 cm.DiscoverConfigPath,
			ConfigFilePath:           "conf/config.yaml",
			ServiceTemplateString:    discoverFile,
			ConfigTemplateString:     discoverConfig,
			AgentImage:               cc.DiscoverImage,
			KmuxConfigPath:           filepath.Join(cm.DiscoverConfigPath, cm.KmuxConfigFileName),
			KmuxConfigTemplateString: kmuxConfig,
			KmuxConfigFileName:       cm.KmuxConfigFileName,
			LogRotateMaxFileSize:     cc.LogRotateMaxSize,
			LogRotateMaxFile:         cc.LogRotateMaxFile,
		},
		{
			AgentName:                cm.HardeningAgent,
			PackageName:              cm.HardeningAgent,
			ServiceName:              cm.HardeningAgent + ".service",
			AgentDir:                 cm.HardeningAgentConfigPath,
			ConfigFilePath:           "conf/config.yaml",
			ServiceTemplateString:    hardeningAgentFile,
			ConfigTemplateString:     hardeningAgentConfig,
			AgentImage:               cc.HardeningAgentImage,
			KmuxConfigPath:           filepath.Join(cm.HardeningAgentConfigPath, cm.KmuxConfigFileName),
			KmuxConfigTemplateString: kmuxConfig,
			KmuxConfigFileName:       cm.KmuxConfigFileName,
			LogRotateMaxFileSize:     cc.LogRotateMaxSize,
			LogRotateMaxFile:         cc.LogRotateMaxFile,
		},
		{
			AgentName:             cm.VMAdapter,
			PackageName:           cm.KubeArmorVMAdapter,
			ServiceName:           cm.KubeArmorVMAdapter + ".service",
			AgentDir:              cm.VmAdapterConfigPath,
			ServiceTemplateString: vmAdapterServiceFile,
			ConfigFilePath:        "vm-adapter-config.yaml",
			ConfigTemplateString:  vmAdapterConfig,
			AgentImage:            cc.KubeArmorVMAdapterImage,
			LogRotateMaxFileSize:  cc.LogRotateMaxSize,
			LogRotateMaxFile:      cc.LogRotateMaxFile,
		},
		{
			AgentName:                cm.SIAAgent,
			PackageName:              cm.SIAAgent,
			ServiceName:              cm.SIAAgent + ".service",
			AgentDir:                 cm.SIAconfigPath,
			ConfigFilePath:           "conf/app.yaml",
			ServiceTemplateString:    siaServiceFile,
			ConfigTemplateString:     siaConfig,
			KmuxConfigPath:           filepath.Join(cm.SIAconfigPath, cm.KmuxConfigFileName),
			KmuxConfigTemplateString: kmuxConfig,
			KmuxConfigFileName:       cm.KmuxConfigFileName,
			AgentImage:               cc.SIAImage,
			LogRotateMaxFileSize:     cc.LogRotateMaxSize,
			LogRotateMaxFile:         cc.LogRotateMaxFile,
		},
	}

	systemdObjects = append(systemdObjects, getSystemdAgentsKmuxConfigs(cc)...)

	// should be installed on control plane?
	for i, obj := range systemdObjects {
		if slices.Contains(workerNodeAgents, obj.AgentName) {
			systemdObjects[i].InstallOnWorkerNode = true
		}

		if obj.AgentName == cm.SummaryEngine && cc.WorkerNode && cc.DeploySumengine {
			systemdObjects[i].InstallOnWorkerNode = true
		}

		if obj.AgentName == cm.SpireAgent && cc.WorkerNode && cc.SpireEnabled {
			systemdObjects[i].InstallOnWorkerNode = true
		}

	}

	cc.SystemdServiceObjects = systemdObjects
	cc.LogRotateTemplateString = logRotateFile
}

func getSystemdAgentsKmuxConfigs(cc *ClusterConfig) []SystemdServiceObject {
	return []SystemdServiceObject{
		{
			AgentName:                cm.VMAdapter,
			AgentDir:                 cm.VmAdapterConfigPath,
			KmuxConfigPath:           filepath.Join(cm.VmAdapterConfigPath, cm.KmuxStateEventFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxStateEventFileName,
			AgentImage:               cc.KubeArmorVMAdapterImage,
		},
		{
			AgentName:                cm.VMAdapter,
			AgentDir:                 cm.VmAdapterConfigPath,
			KmuxConfigPath:           filepath.Join(cm.VmAdapterConfigPath, cm.KmuxAlertsFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxAlertsFileName,
			AgentImage:               cc.KubeArmorVMAdapterImage,
		},
		{
			AgentName:                cm.VMAdapter,
			AgentDir:                 cm.VmAdapterConfigPath,
			KmuxConfigPath:           filepath.Join(cm.VmAdapterConfigPath, cm.KmuxLogsFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxLogsFileName,
			AgentImage:               cc.KubeArmorVMAdapterImage,
		},
		{
			AgentName:                cm.VMAdapter,
			AgentDir:                 cm.VmAdapterConfigPath,
			KmuxConfigPath:           filepath.Join(cm.VmAdapterConfigPath, cm.KmuxPoliciesFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxPoliciesFileName,
			AgentImage:               cc.KubeArmorVMAdapterImage,
		},
		{
			AgentName:                cm.VMAdapter,
			AgentDir:                 cm.VmAdapterConfigPath,
			KmuxConfigPath:           filepath.Join(cm.VmAdapterConfigPath, cm.KmuxAnnotationFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxAnnotationFileName,
			AgentImage:               cc.KubeArmorVMAdapterImage,
		},
		{
			AgentName:                cm.VMAdapter,
			AgentDir:                 cm.VmAdapterConfigPath,
			KmuxConfigPath:           filepath.Join(cm.VmAdapterConfigPath, cm.KmuxPoliciesListFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxPoliciesListFileName,
			AgentImage:               cc.KubeArmorVMAdapterImage,
		},
		{
			AgentName:                cm.SummaryEngine,
			AgentDir:                 cm.SumEngineConfigPath,
			KmuxConfigPath:           filepath.Join(cm.SumEngineConfigPath, cm.KmuxSummaryFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxSummaryFileName,
			AgentImage:               cc.SumEngineImage,
		},
		{
			AgentName:                cm.SummaryEngine,
			AgentDir:                 cm.SumEngineConfigPath,
			KmuxConfigPath:           filepath.Join(cm.SumEngineConfigPath, cm.KmuxAlertsFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxAlertsFileName,
			AgentImage:               cc.SumEngineImage,
		},
		{
			AgentName:                cm.SummaryEngine,
			AgentDir:                 cm.SumEngineConfigPath,
			KmuxConfigPath:           filepath.Join(cm.SumEngineConfigPath, cm.KmuxLogsFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxLogsFileName,
			AgentImage:               cc.SumEngineImage,
		},
		{
			AgentName:                cm.DiscoverAgent,
			AgentDir:                 cm.DiscoverConfigPath,
			KmuxConfigPath:           filepath.Join(cm.DiscoverConfigPath, cm.KmuxSummaryFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxSummaryFileName,
			AgentImage:               cc.DiscoverImage,
		},
		{
			AgentName:                cm.DiscoverAgent,
			AgentDir:                 cm.DiscoverConfigPath,
			KmuxConfigPath:           filepath.Join(cm.DiscoverConfigPath, cm.KmuxPolicyFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxPolicyFileName,
			AgentImage:               cc.DiscoverImage,
		},
		{
			AgentName:                cm.HardeningAgent,
			AgentDir:                 cm.HardeningAgentConfigPath,
			KmuxConfigPath:           filepath.Join(cm.HardeningAgentConfigPath, cm.KmuxSummaryFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxSummaryFileName,
			AgentImage:               cc.HardeningAgentImage,
		},
		{
			AgentName:                cm.HardeningAgent,
			AgentDir:                 cm.HardeningAgentConfigPath,
			KmuxConfigPath:           filepath.Join(cm.HardeningAgentConfigPath, cm.KmuxPolicyFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxPolicyFileName,
			AgentImage:               cc.HardeningAgentImage,
		},
		{
			AgentName:                cm.PEAAgent,
			AgentDir:                 cm.PEAconfigPath,
			KmuxConfigPath:           filepath.Join(cm.PEAconfigPath, cm.KmuxPoliciesFileName),
			KmuxConfigTemplateString: kmuxPublisherConfig,
			KmuxConfigFileName:       cm.KmuxPoliciesFileName,
			AgentImage:               cc.PEAImage,
		},
		{
			AgentName:                cm.PEAAgent,
			AgentDir:                 cm.PEAconfigPath,
			KmuxConfigPath:           filepath.Join(cm.PEAconfigPath, cm.KmuxStateEventFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxStateEventFileName,
			AgentImage:               cc.PEAImage,
		},
		{
			AgentName:                cm.PEAAgent,
			AgentDir:                 cm.PEAconfigPath,
			KmuxConfigPath:           filepath.Join(cm.PEAconfigPath, cm.KmuxPoliciesListFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxPoliciesListFileName,
			AgentImage:               cc.PEAImage,
		},
		{
			AgentName:                cm.FeederService,
			AgentDir:                 cm.FSconfigPath,
			KmuxConfigPath:           filepath.Join(cm.FSconfigPath, cm.KmuxAlertsFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxAlertsFileName,
			AgentImage:               cc.FeederImage,
		},
		{
			AgentName:                cm.FeederService,
			AgentDir:                 cm.FSconfigPath,
			KmuxConfigPath:           filepath.Join(cm.FSconfigPath, cm.KmuxLogsFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxLogsFileName,
			AgentImage:               cc.FeederImage,
		},
		{
			AgentName:                cm.FeederService,
			AgentDir:                 cm.FSconfigPath,
			KmuxConfigPath:           filepath.Join(cm.FSconfigPath, cm.KmuxSummaryFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxSummaryFileName,
			AgentImage:               cc.FeederImage,
		},
		{
			AgentName:                cm.FeederService,
			AgentDir:                 cm.FSconfigPath,
			KmuxConfigPath:           filepath.Join(cm.FSconfigPath, cm.KmuxPolicyFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxPolicyFileName,
			AgentImage:               cc.FeederImage,
		},
		{
			AgentName:                cm.SIAAgent,
			AgentDir:                 cm.SIAconfigPath,
			KmuxConfigPath:           filepath.Join(cm.SIAconfigPath, cm.KmuxStateEventFileName),
			KmuxConfigTemplateString: kmuxConsumerConfig,
			KmuxConfigFileName:       cm.KmuxStateEventFileName,
			AgentImage:               cc.SIAImage,
		},
	}
}

// placeServiceFiles copies service files
func (cc *ClusterConfig) placeServiceFiles() error {
	configArgs := map[string]any{
		"WorkerNode":     cc.WorkerNode,
		"SystemdVersion": getSystemdVersion(),
		"ReleaseVersion": cc.AgentsVersion,
		"ProxyEnabled":   cc.Proxy.Enabled,
		"ProxyAddress":   cc.Proxy.Address,
		"ProxySaaSAddr":  cc.Proxy.SaaSAddr,
		"ProxyExtraArgs": cc.Proxy.ExtraArgs,
		"JoinToken":      cc.JoinToken,
	}

	if cc.Proxy.Address != "" {
		configArgs["ProxyEnabled"] = true
	}

	if cc.AdditionalArgs != nil {
		maps.Copy(configArgs, cc.AdditionalArgs)
	}

	for _, obj := range cc.SystemdServiceObjects {
		if cc.WorkerNode && !obj.InstallOnWorkerNode {
			continue
		}
		if obj.AgentName == cm.SummaryEngine && cc.WorkerNode && !cc.DeploySumengine {
			continue
		}
		if obj.AgentName == cm.HardeningAgent && semver.Compare(cc.AgentsVersion, "v0.9.4") >= 0 {
			continue
		}

		configArgs["CPUQuota"] = fmt.Sprintf("%v%s", cc.AgentsResource.CPUQuota, "%")
		configArgs["MemoryMax"] = fmt.Sprintf("%vM", cc.AgentsResource.MemoryMax)
		configArgs["MemoryHigh"] = fmt.Sprintf("%vM", cc.AgentsResource.MemoryHigh)

		if obj.AgentName == cm.KubeArmor {
			configArgs["CPUQuota"] = fmt.Sprintf("%v%s", cc.KaResource.CPUQuota, "%")
			configArgs["MemoryMax"] = fmt.Sprintf("%vM", cc.KaResource.MemoryMax)
			configArgs["MemoryHigh"] = fmt.Sprintf("%vM", cc.KaResource.MemoryHigh)
		}

		if obj.ServiceTemplateString != "" {
			if obj.AgentName == cm.RRA {
				// place service file for RRA
				cc.TemplateFuncs = sprig.GenericFuncMap()
				_, err := copyOrGenerateFile("", cm.SystemdDir, obj.ServiceName, cc.TemplateFuncs, obj.ServiceTemplateString, configArgs)
				if err != nil {
					return err
				}
				// place timer file for RRA
				_, err = copyOrGenerateFile("", cm.SystemdDir, "accuknox-rra.timer", cc.TemplateFuncs, obj.TimerTemplateString, configArgs)
				if err != nil {
					return err
				}

			} else {
				_, err := copyOrGenerateFile("", cm.SystemdDir, obj.ServiceName, cc.TemplateFuncs, obj.ServiceTemplateString, configArgs)
				if err != nil {
					return err
				}

				//place timer file if exists
				if obj.TimerTemplateString != "" {
					_, err = copyOrGenerateFile("", cm.SystemdDir, obj.AgentName+".timer", cc.TemplateFuncs, obj.TimerTemplateString, configArgs)
					if err != nil {
						return err
					}
				}

				if cc.LogRotateTemplateString != "" {
					logRotate := map[string]any{
						"AgentDir":             obj.AgentDir,
						"PackageName":          obj.PackageName,
						"LogRotateMaxFileSize": obj.LogRotateMaxFileSize,
						"LogRotateMaxFile":     obj.LogRotateMaxFile,
					}
					_, err = copyOrGenerateFile("", cm.LogrotateDir, obj.PackageName, cc.TemplateFuncs, cc.LogRotateTemplateString, logRotate)
					if err != nil {
						fmt.Println(err.Error())
						return err
					}
					logRotate["PackageName"] = obj.PackageName + "-err"
					_, err = copyOrGenerateFile("", cm.LogrotateDir, obj.PackageName+"-err", cc.TemplateFuncs, cc.LogRotateTemplateString, logRotate)
					if err != nil {
						fmt.Println(err.Error())
						return err
					}
				}
			}
		}
	}

	return nil
}

func (cc *ClusterConfig) DownloadAgent(agentName, agentRepo, agentTag, downloadDir string) (string, error) {
	if downloadDir == "" {
		downloadDir = cm.DownloadDir
	}
	if err := os.MkdirAll(downloadDir, 0750); err != nil {
		return "", err
	}

	ctx := context.Background()
	repo, err := remote.NewRepository(agentRepo)
	if err != nil {
		return "", err
	}
	repo.Client = cc.ORASClient
	repo.PlainHTTP = cc.PlainHTTP

	desc, err := repo.Resolve(ctx, agentTag)
	if err != nil {
		tagSuffix := "_" + runtime.GOOS + "-" + runtime.GOARCH
		if !strings.HasSuffix(agentTag, tagSuffix) {
			newTag := agentTag + tagSuffix
			desc, err = repo.Resolve(ctx, newTag)
			if err != nil {
				return "", err
			}
			agentTag = newTag
		}
	}

	manifestBytes, err := content.FetchAll(ctx, repo, desc)
	if err != nil {
		return "", err
	}
	var manifest ocispec.Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return "", err
	}
	if len(manifest.Layers) == 0 {
		return "", errors.New("no layers in manifest")
	}
	layer := manifest.Layers[0]

	fileName := path.Join(downloadDir, agentName+"_"+agentTag+".tar.gz")

	var offset int64
	if info, err := os.Stat(fileName); err == nil {
		offset = info.Size()
	}
	if offset >= layer.Size {
		if err := verifyDigest(fileName, layer.Digest); err == nil {
			return fileName, nil
		}
		// Size matches but content doesn't - corrupt, start over.
		offset = 0
		if err := os.Remove(fileName); err != nil {
			return "", err
		}
	}

	schema := "http"
	if !repo.PlainHTTP {
		schema = "https"
	}
	registry := repo.Reference.Registry
	if registry == cm.DockerHubRegisty {
		registry = cm.DockerHubRegistyReplace
	}
	blobURL := fmt.Sprintf("%s://%s/v2/%s/blobs/%s",
		schema, registry, repo.Reference.Repository, layer.Digest.String())

	req, err := http.NewRequestWithContext(ctx, "GET", blobURL, nil)
	if err != nil {
		return "", err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := repo.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var flags int
	switch resp.StatusCode {
	case http.StatusPartialContent:
		// Server honored the range - append to existing partial file.
		flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	case http.StatusOK:
		// Server ignored Range (or offset was 0) and is sending the
		// full blob - must overwrite, not append.
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
		offset = 0
	default:
		return "", fmt.Errorf("unexpected HTTP status: %s", resp.Status)
	}

	out, err := os.OpenFile(filepath.Clean(fileName), flags, 0600)
	if err != nil {
		return "", err
	}

	_, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}

	if err := verifyDigest(fileName, layer.Digest); err != nil {
		_ = os.Remove(fileName) // don't leave a corrupt file for the next run to trust
		return "", fmt.Errorf("downloaded file failed digest verification: %w", err)
	}

	return fileName, nil
}

// verifyDigest checks that the file on disk matches the expected OCI digest.
func verifyDigest(fileName string, want digest.Digest) error {
	f, err := os.Open(filepath.Clean(fileName))
	if err != nil {
		return err
	}
	defer f.Close()

	verifier := want.Verifier()
	if _, err := io.Copy(verifier, f); err != nil {
		return err
	}
	if !verifier.Verified() {
		return fmt.Errorf("digest mismatch for %s", fileName)
	}
	return nil
}

// ExtractAgent extracts agent tar
func ExtractAgent(fileName string) error {
	file, err := os.Open(filepath.Clean(fileName))
	if err != nil {
		fmt.Println("Error opening file:", fileName, err)
		return err
	}
	defer file.Close()

	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		fmt.Println("Error creating gzip reader:", err)
		return err
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)

	isAllowed := func(name string) bool {
		normalized := strings.TrimPrefix(name, "/")
		for _, prefix := range allowedPrefixes {
			if strings.HasPrefix(normalized, prefix) {
				return true
			}
		}
		return false
	}

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("Error reading tar header:", err)
			return err
		}
		if header.Typeflag == tar.TypeDir {
			continue
		}

		if !isAllowed(header.Name) {
			continue
		}

		rootDir := "/"

		// Extract the file
		filename := filepath.Join(rootDir, header.Name) // #nosec G305

		// Create parent directories if not exist

		err = os.MkdirAll(filepath.Dir(filename), 0o755) // #nosec G301 G703
		if err != nil {
			return err
		}

		tmpFilename := filename + ".tmp"

		outFile, err := os.Create(filepath.Clean(tmpFilename)) // #nosec G703
		if err != nil {
			return err
		}

		_, err = io.Copy(outFile, tarReader) // #nosec G110
		if err != nil {
			outFile.Close()
			os.Remove(tmpFilename)
			return err
		}

		// Set execute permissions for the binaries before the rename
		if header.Mode&0o111 != 0 {
			if err := outFile.Chmod(0o755); err != nil { // #nosec G302
				outFile.Close()
				os.Remove(tmpFilename)
				return err
			}
		}

		if err := outFile.Close(); err != nil {
			os.Remove(tmpFilename)
			return err
		}
		if err := os.Rename(tmpFilename, filename); err != nil {
			os.Remove(tmpFilename)
			return err
		}

	}

	return nil
}

// InstallAgent downloads agent using downloadAgent.
// It disables the systemd service first if it is running
func (cc *ClusterConfig) installAgent(agentName, agentRepo, agentTag string) error {
	fileName, err := cc.DownloadAgent(agentName, agentRepo, agentTag, "")
	if err != nil {
		return err
	}

	err = ExtractAgent(fileName)
	if err != nil {
		return err
	}

	return nil
}

// SystemdInstall downloads agents and installs them.
// It doesn't deal with custom configuration
func (cc *ClusterConfig) SystemdInstall() error {
	// Verify BTF installation
	btfPresent, err := verifyBTF()
	if (cc.SkipBTFCheck && cc.SystemMonitorPath != "") || cc.SystemMonitorPath != "" {
		// skip explicitly specified with system monitor OR system monitor specified
		logger.Warn("Skipping BTF check. Using system monitor at: %s", cc.SystemMonitorPath)
	} else if cc.SkipBTFCheck {
		// we don't care about system monitor or BTF
		logger.Warn("Skipping BTF check...")
	} else {
		// BTF not present, we need to fail
		if err != nil {
			return fmt.Errorf("failed to look for BTF info: %s", err.Error())
		} else if !btfPresent {
			return fmt.Errorf("BTF info not found. Please use '--skip-btf-check' if you want to force install")
		}
	}

	for _, obj := range cc.SystemdServiceObjects {
		// skip installing on worker node
		if cc.WorkerNode && !obj.InstallOnWorkerNode {
			continue
		}
		if obj.AgentImage == "" || obj.PackageName == "" {
			continue
		}

		if cc.Proxy.Enabled && obj.AgentName == cm.SpireAgent {
			continue
		}

		if (cc.Tls.RMQEnabled || cc.Tls.Enabled) && obj.AgentName == cm.RelayServer {
			continue
		}

		if !cc.SkipDownload {
			// stop existing service first otherwise errors are encountered due to
			// busy binary
			err := StopSystemdService(obj.ServiceName, false, false)
			if err != nil {
				logger.Warn("Failed to stop existing systemd service %s: %s", obj.ServiceName, err.Error())
			}
		}

		if obj.AgentName == cm.SummaryEngine && cc.WorkerNode && !cc.DeploySumengine {
			continue
		}

		if obj.AgentName == cm.HardeningAgent && !cc.EnableHardeningAgent {
			continue
		}

		if obj.AgentName == cm.DiscoverAgent && !cc.DeployDiscover {
			continue
		}

		if !cc.SkipDownload {
			logger.Print("Downloading Agent - %s | Image - %s", obj.AgentName, obj.AgentImage)
			packageMeta := splitLast(obj.AgentImage, ":")

			err = cc.installAgent(obj.AgentName, packageMeta[0], packageMeta[1])
			if err != nil {
				return err
			}

			logger.Print("%s version %s downloaded successfully\n", obj.AgentName, packageMeta[1])
		}
	}

	err = cc.placeServiceFiles()
	if err != nil {
		return err
	}
	if !cc.SkipDownload {
		logger.PrintSuccess("All agents downloaded successfully.")
	}

	return nil
}

func StartSystemdService(serviceName string) error {
	if serviceName == "" {
		return nil
	}
	ctx := context.Background()
	// Connect to systemd dbus
	conn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer conn.Close()

	// reload systemd config, equivalent to systemctl daemon-reload
	if err := conn.ReloadContext(ctx); err != nil {
		return fmt.Errorf("failed to reload systemd configuration: %v", err)
	}

	// enable service
	_, _, err = conn.EnableUnitFilesContext(ctx, []string{serviceName}, false, true)
	if err != nil {
		return fmt.Errorf("failed to enable %s: %v", serviceName, err)
	}

	// Start the service
	ch := make(chan string, 1)
	if _, err := conn.RestartUnitContext(ctx, serviceName, "replace", ch); err != nil {
		return fmt.Errorf("failed to start %s: %v", serviceName, err)
	}
	logger.Print("Started %s", serviceName)

	return nil
}

func StopSystemdService(serviceName string, skipDeleteDisable, force bool) error {
	ctx := context.Background()
	conn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer conn.Close()

	loaded := true
	state := ""
	property, err := conn.GetUnitPropertyContext(ctx, serviceName, "ActiveState")
	if err != nil {
		if !strings.Contains(err.Error(), "not loaded") {
			return fmt.Errorf("failed to check service status: %v", err)
		}
		loaded = false
	} else {
		state, _ = property.Value.Value().(string)
	}

	if loaded && state != "inactive" && state != "failed" {
		stopChan := make(chan string, 1)
		if _, err := conn.StopUnitContext(ctx, serviceName, "replace", stopChan); err != nil {
			if !strings.Contains(err.Error(), "not loaded") {
				return fmt.Errorf("failed to stop existing %s service: %v", serviceName, err)
			}
		} else {
			logger.Info1("Stopping existing %s...", serviceName)
			select {
			case res := <-stopChan:
				if res != "done" {
					logger.Error("Stop job for %s finished with result %q", serviceName, res)
				} else {
					logger.Info1("%s stopped successfully.", serviceName)
				}
			case <-time.After(2 * time.Minute):
				logger.Error("Timed out waiting for %s to stop", serviceName)
			}
		}
	}

	if loaded {
		killLeftovers(ctx, conn, serviceName)
	}

	if !skipDeleteDisable {
		if _, err := conn.DisableUnitFilesContext(ctx, []string{serviceName}, false); err != nil {
			if !strings.Contains(err.Error(), "does not exist") &&
				!strings.Contains(err.Error(), "No such file or directory") {
				logger.Error("Failed to disable %s : %v", serviceName, err)
				return err
			}
		} else {
			logger.Info1("Disabled %s", serviceName)
		}

		svcFilePath := cm.SystemdDir + serviceName
		if err := os.Remove(svcFilePath); err != nil {
			if !os.IsNotExist(err) {
				logger.Error("Failed to delete %s file: %v", serviceName, err)
				return err
			}
		}

		// reload systemd config, equivalent to systemctl daemon-reload
		if err := conn.ReloadContext(ctx); err != nil {
			return fmt.Errorf("failed to reload systemd configuration: %v", err)
		}
	}

	return nil
}
func killLeftovers(ctx context.Context, conn *dbus.Conn, serviceName string) {
	if err := conn.KillUnitWithTarget(ctx, serviceName, dbus.All, int32(syscall.SIGTERM)); err != nil {
		if !strings.Contains(err.Error(), "not loaded") {
			logger.Info1("No leftover processes for %s (%v)", serviceName, err)
		}
		return
	}

	time.Sleep(5 * time.Second)

	if err := conn.KillUnitWithTarget(ctx, serviceName, dbus.All, int32(syscall.SIGKILL)); err != nil {
		logger.Info1("SIGKILL of leftovers for %s: %v", serviceName, err)
	}
}

func Deletedir(dirName string) {
	//	Clean Up
	err := os.RemoveAll(dirName)
	if err != nil && !os.IsNotExist(err) {
		// Check if the error is due to the directory not existing
		logger.Error("error deleting %s : %v", dirName, err)
	}
}

func DeboardSystemd(nodeType NodeType) error {
	pseudoCC := new(ClusterConfig)
	pseudoCC.CreateSystemdServiceObjects()

	var failures []error
	for _, obj := range pseudoCC.SystemdServiceObjects {
		if obj.ServiceName == "" {
			continue
		}
		failureCount := len(failures)
		installed := false
		for _, path := range []string{cm.SystemdDir + obj.ServiceName, obj.AgentDir, cm.LogrotateDir + obj.PackageName} {
			if _, err := os.Lstat(path); err == nil {
				installed = true
			} else if !os.IsNotExist(err) {
				failures = append(failures, err)
			}
		}
		if !installed {
			continue
		}
		err := StopSystemdService(obj.ServiceName, false, false)
		if err != nil {
			logger.Error("error stopping %s: %s", obj.ServiceName, err)
			failures = append(failures, fmt.Errorf("removing %s: %w", obj.ServiceName, err))
			continue
		}

		for _, path := range []string{obj.AgentDir, cm.LogrotateDir + obj.PackageName} {
			if _, err := os.Lstat(path); os.IsNotExist(err) {
				continue
			}
			if err := os.RemoveAll(path); err != nil {
				failures = append(failures, cm.FileRemovalError(err, path, true))
			}
		}
		if len(failures) == failureCount {
			logger.PrintSuccess("%s removed successfully.", obj.AgentName)
		}
	}

	knoxctlDir := filepath.Clean(filepath.Join(cm.SystemdKnoxctlDir, cm.KnoxctlConfigFilename))
	err := os.Remove(knoxctlDir)
	if err != nil && !os.IsNotExist(err) {
		logger.Warn("Failed to remove dir %s: %s", knoxctlDir, err.Error())
		failures = append(failures, cm.FileRemovalError(err, knoxctlDir, false))
	}

	return errors.Join(failures...)
}

func CheckInstalledSystemdServices() ([]string, error) {
	allAgents := []string{"kubearmor", cm.KubeArmorVMAdapter, cm.RelayServer, cm.PEAAgent, cm.SIAAgent, cm.FeederService, cm.SpireAgent, cm.SummaryEngine, cm.DiscoverAgent, cm.HardeningAgent}
	installedAgents := make([]string, 0)

	for _, agent := range allAgents {
		filePath := cm.SystemdPath + agent + ".service"
		if _, err := os.Stat(filePath); err == nil {
			// found service file means we have agents as systemd service
			installedAgents = append(installedAgents, agent)
		} else if !os.IsNotExist(err) {
			logger.Warn("Error checking service file %s: %v", filePath, err)
			continue
		}
	}

	return installedAgents, nil
}

func InstallAgent(agentName, agentRepo, agentTag string) error {
	fileName, err := DownloadAgent(agentName, agentRepo, agentTag)
	if err != nil {
		return err
	}

	err = ExtractAgent(fileName)
	if err != nil {
		return err
	}

	return nil
}

// downloadAgent downloads agents as OCI artifacts
func DownloadAgent(agentName, agentRepo, agentTag string) (string, error) {
	fs, err := file.New(cm.DownloadDir)
	if err != nil {
		return "", err
	}
	defer fs.Close()

	// 1. Connect to a remote repository
	ctx := context.Background()
	repo, err := remote.NewRepository(agentRepo)
	if err != nil {
		return "", err
	}

	// repo.Client = cc.ORASClient
	// repo.PlainHTTP = cc.PlainHTTP

	_, err = oras.Copy(ctx, repo, agentTag, fs, agentTag, oras.DefaultCopyOptions)
	if err != nil {
		return "", err
	}

	filepath := path.Join(cm.DownloadDir, agentName+"_"+agentTag+".tar.gz")
	return filepath, nil
}

// wraps around journalctl
// could've used bindings from systemd-go but they require CGO, adding which
// would make it impossible to run knoxctl in any environment
func runJournalCTLCommand(args ...string) ([]byte, error) {
	// #nosec G204 -- journalctl args are internally controlled and no shell is used
	journalCTLCommand := exec.Command("journalctl", args...)

	data, err := journalCTLCommand.CombinedOutput()
	if err != nil {
		return nil, err
	}

	return data, nil
}

func DumpSystemdLogs(sysdumpDir string, services []string) {
	for _, service := range services {
		logs, err := runJournalCTLCommand("--no-pager", "-u", service)
		if err != nil {
			logger.Warn("Error while getting logs from %s: %s", service, err.Error())
		} else {
			filename := filepath.Join(sysdumpDir, service+".log")
			err := os.WriteFile(filename, logs, 0o644) // #nosec G306 need perms for archiving
			if err != nil {
				logger.Warn("Error while writing logs to file %s: %s", filename, err.Error())
				continue
			}
		}
	}
}

// takes in full paths, reads files from source recursively and dumps them
// to destination
func readAndDumpDir(sourceDirPath, destDirPath string) error {
	err := filepath.WalkDir(sourceDirPath, func(path string, d fs.DirEntry, err error) error {
		if d == nil {
			return nil
		}

		relativePath, err := filepath.Rel(sourceDirPath, path)
		if err != nil {
			return err
		}

		var sysdumpFullPath string
		sysdumpFullPath = filepath.Join(destDirPath, relativePath)

		if d.Name() == "/" || relativePath == "/" {
			return fmt.Errorf("Invalid path %s", d.Name())
		}

		if d.IsDir() {
			errMkdir := os.MkdirAll(sysdumpFullPath, 0o755) // #nosec G301 perms needed for archiving
			if errMkdir != nil {
				return errMkdir
			}

			return nil
		}

		fileinfo, err := d.Info()
		if err != nil {
			return err
		}

		// skip binaries etc
		if !d.Type().IsRegular() || strings.Contains(fileinfo.Mode().String(), "x") {
			logger.Warn("Skipping file %s", path)
			return nil
		}

		// #nosec G122 -- parameters are controlled
		fileContent, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return err
		}

		if len(fileContent) == 0 {
			logger.Warn("Skipping empty file %s", path)
			return nil
		}

		// #nosec G122 G703 G306 -- parameters are controlled
		err = os.WriteFile(sysdumpFullPath, fileContent, 0o644) // #nosec G306 need perms for archiving
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

// takes in full paths and copies the given file
func readAndDumpFile(sourceFilePath, destFilePath string) error {
	if sourceFilePath == "/" || destFilePath == "/" {
		return fmt.Errorf("Invalid path '\\/'")
	}

	_, err := os.Stat(sourceFilePath)
	if err != nil {
		return err
	}

	sourceFileContent, err := os.ReadFile(filepath.Clean(sourceFilePath))
	if err != nil {
		return err
	}

	// #nosec G703 G306 -- parameters are controlled
	err = os.WriteFile(destFilePath, sourceFileContent, 0o644) // #nosec G306 perms needed for archiving
	if err != nil {
		return err
	}

	return nil
}

func DumpSystemdAgentInstallation(sysdumpDir string) {
	pseudoCC := new(ClusterConfig)
	pseudoCC.CreateSystemdServiceObjects()

	for _, service := range pseudoCC.SystemdServiceObjects {
		if service.AgentDir != "" {
			if err := readAndDumpDir(service.AgentDir, filepath.Join(sysdumpDir, service.AgentName)); err != nil && !os.IsNotExist(err) {
				logger.Warn("Failed to copy files form %s to %s: %s", service.AgentDir, sysdumpDir, err.Error())
			}
		}

		if service.ServiceName != "" {
			systemdServicePath := filepath.Join(cm.SystemdDir, service.ServiceName)
			sysdumpServicePath := filepath.Join(sysdumpDir, service.ServiceName)
			if err := readAndDumpFile(systemdServicePath, sysdumpServicePath); err != nil && !os.IsNotExist(err) {
				logger.Warn("Failed to copy files form %s to %s: %s", systemdServicePath, sysdumpServicePath, err.Error())
			}
		}
	}
}

func DumpSystemdKnoxctlDir(sysdumpDir string) {
	knoxctlDir := "/opt/knoxctl"
	if err := readAndDumpDir(knoxctlDir, filepath.Join(sysdumpDir, "knoxctl")); err != nil {
		logger.Warn("Failed to copy files form %s to %s: %s", knoxctlDir, sysdumpDir, err.Error())
	}
}

// ConvertCronToSystemd converts a crontab schedule into a systemd timer schedule format.
func ConvertCronToSystemd(schedule string) (string, error) {
	fields := strings.Fields(schedule)

	// Validate that the schedule has exactly 5 fields.
	if len(fields) != 5 {
		return "", fmt.Errorf("invalid schedule format: expected 5 fields (minute, hour, day, month, weekday)")
	}

	weekDays := map[string]string{
		"0": "Sun",
		"1": "Mon",
		"2": "Tue",
		"3": "Wed",
		"4": "Thu",
		"5": "Fri",
		"6": "Sat",
		"7": "Sun",
	}

	minute := fields[0]
	hour := fields[1]
	day := fields[2]
	month := fields[3]
	weekDay := weekDays[fields[4]]

	// Construct the systemd schedule using the template.
	scheduleTemplate := "%s *-%s-%s %s:%s:00"
	finalSchedule := fmt.Sprintf(scheduleTemplate, weekDay, month, day, hour, minute)

	return finalSchedule, nil
}

func agentRestartServices() []string {
	var config ClusterConfig
	config.CreateSystemdServiceObjects()
	services := []string{"omni.service"}
	for _, service := range config.SystemdServiceObjects {
		if service.ServiceName != "" {
			services = append(services, service.ServiceName)
		}
	}
	slices.Sort(services)
	return slices.Compact(services)
}

func ResetRestartCount(exclude map[string]bool) error {
	if runtime.GOOS == "linux" && os.Geteuid() != 0 {
		return fmt.Errorf("resetting systemd restart counters requires administrator privileges: %w", os.ErrPermission)
	}

	var failures []error
	for _, service := range agentRestartServices() {
		if exclude[service] || exclude[strings.TrimSuffix(service, ".service")] {
			continue
		}
		if err := ResetRestartCounter(service); err != nil {
			failures = append(failures, err)
		}
	}

	return errors.Join(failures...)
}

func ResetRestartCounter(service string) error {
	if service == "" {
		return nil
	}
	ctx := context.Background()

	dConn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer dConn.Close()

	return resetRestartCounter(ctx, service, dConn)
}

type restartCounterConnection interface {
	GetUnitPropertyContext(context.Context, string, string) (*dbus.Property, error)
	ResetFailedUnitContext(context.Context, string) error
	StartUnitContext(context.Context, string, string, chan<- string) (int, error)
}

func resetRestartCounter(ctx context.Context, service string, conn restartCounterConnection) error {
	loadState, err := conn.GetUnitPropertyContext(ctx, service, "LoadState")
	if isSystemdUnitNotLoaded(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("checking %s: %w", service, err)
	}
	if loadState.Value.Value() == "not-found" {
		return nil
	}
	if err := conn.ResetFailedUnitContext(ctx, service); err != nil {
		if isSystemdUnitNotLoaded(err) {
			return nil
		}
		return fmt.Errorf("failed to reset restart counter for %s: %w", service, err)
	}

	ch := make(chan string, 1)
	_, err = conn.StartUnitContext(ctx, service, "replace", ch)
	if err != nil {
		if isSystemdUnitNotLoaded(err) {
			return nil
		}
		return fmt.Errorf("failed to start %s: %w", service, err)
	}

	select {
	case msg := <-ch:
		if msg != "done" {
			return fmt.Errorf("failed to start %s: job result %q", service, msg)
		}
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(20 * time.Second):
		return fmt.Errorf("timeout waiting for %s to start", service)
	}

	return nil
}

func isSystemdUnitNotLoaded(err error) bool {
	var dbusErr godbus.Error
	if errors.As(err, &dbusErr) {
		return dbusErr.Name == "org.freedesktop.systemd1.NoSuchUnit" || dbusErr.Name == "org.freedesktop.DBus.Error.UnknownObject"
	}
	return false
}

func GetSystemdServiceStatus(name string) (string, error) {
	ctx := context.Background()
	status := ""
	// Connect to systemd dbus
	conn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to connect to systemd: %v", err)
	}
	defer conn.Close()

	props, err := conn.GetUnitPropertiesContext(ctx, name)
	if err != nil {
		return "", fmt.Errorf("failed to get properties for service %s: %v", name, err)
	}
	status, ok := props["ActiveState"].(string)
	if !ok {
		return "", fmt.Errorf("could not interpret ActiveState for %s", name)
	}

	return status, nil
}

// PrintAgentRestartCounts reads counters without starting or resetting services.
func PrintAgentRestartCounts(ctx context.Context, out io.Writer, exclude map[string]bool) error {
	conn, err := dbus.NewWithContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to connect to systemd: %w", err)
	}
	defer conn.Close()
	read := func(ctx context.Context, service string) (map[string]any, error) {
		properties, err := conn.GetAllPropertiesContext(ctx, service)
		if isSystemdUnitNotLoaded(err) {
			return nil, errRestartUnitNotLoaded
		}
		return properties, err
	}
	return printAgentRestartCounts(ctx, out, agentRestartServices(), exclude, read)
}
