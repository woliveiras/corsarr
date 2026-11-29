package catalog

import (
	"fmt"
	"path/filepath"
	"strconv"

	containerruntime "github.com/woliveiras/corsarr/internal/runtime"
	"github.com/woliveiras/corsarr/internal/services"
)

const RuntimeCatalogVerifiedAt = "2026-11-28"

type RuntimeOptions struct {
	Timezone         string
	PUID             int
	PGID             int
	AllowJellyfinLAN bool
}

type RuntimeManifest struct {
	ApplicationID       string
	Image               string
	HostPort            int
	ContainerPort       int
	ConfigTarget        string
	MediaTarget         string
	SupportsUserMapping bool
	RequiresInit        bool
	SourceURL           string
}

type RuntimeAttribution struct {
	ApprovedImage string
	ImageSource   string
}

type RuntimeCatalog struct {
	manifests map[string]RuntimeManifest
}

type approvedImage struct {
	repository          string
	digest              string
	configTarget        string
	mediaTarget         string
	containerPort       int
	supportsUserMapping bool
	requiresInit        bool
	sourceURL           string
}

var approvedImages = map[string]approvedImage{
	"qbittorrent": {
		repository: "lscr.io/linuxserver/qbittorrent", digest: "sha256:1fa2f9692501f27ce51c4fffd771d63ec38f1163cb648941c324344b7c5a3915",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://docs.linuxserver.io/images/docker-qbittorrent/",
	},
	"prowlarr": {
		repository: "lscr.io/linuxserver/prowlarr", digest: "sha256:2806c9b763810589c42157730d547c293639e55c7610e9f5069314854639ec48",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://docs.linuxserver.io/images/docker-prowlarr/",
	},
	"lazylibrarian": {
		repository: "lscr.io/linuxserver/lazylibrarian", digest: "sha256:921a298a5c03e677172275c57c767110987a4a6f2367e9529b6333fab9d58700",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://docs.linuxserver.io/images/docker-lazylibrarian/",
	},
	"lidarr": {
		repository: "ghcr.io/hotio/lidarr", digest: "sha256:ee42b2ea1e4499028300a0d957a0a1bae8e19a5ffe7f788f09448cabf884c426",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://hotio.dev/containers/lidarr/",
	},
	"radarr": {
		repository: "lscr.io/linuxserver/radarr", digest: "sha256:044788f5508b7f67a3e0368cdd142c77c4d4cd5aec2efaba53e1a68b6b6231e7",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://docs.linuxserver.io/images/docker-radarr/",
	},
	"sonarr": {
		repository: "lscr.io/linuxserver/sonarr", digest: "sha256:5c943771636f8f13b833efc0eae81b9373737435a262503a29157842c052ed0b",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://docs.linuxserver.io/images/docker-sonarr/",
	},
	"jellyseerr": {
		repository: "ghcr.io/seerr-team/seerr", digest: "sha256:aadee014b40e28cf9aa4928bc9d1183a6eb08f8c44d543cddc9efdcb16549be2",
		configTarget: "/app/config", mediaTarget: "/data",
		requiresInit: true, sourceURL: "https://docs.seerr.dev/getting-started/docker",
	},
	"jellyfin": {
		repository: "lscr.io/linuxserver/jellyfin", digest: "sha256:1c60c32d1de1529cc58ea6c7879dd47f89d0d88082b085a66214243de3150b5c",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://docs.linuxserver.io/images/docker-jellyfin/",
	},
	"bazarr": {
		repository: "ghcr.io/hotio/bazarr", digest: "sha256:e4205ddef34ddaae2debe3a7f5eb81472dd7e86e062802474e56ebcafb1996b3",
		configTarget: "/config", mediaTarget: "/data", supportsUserMapping: true,
		sourceURL: "https://hotio.dev/containers/bazarr/",
	},
	"fileflows": {
		repository: "revenz/fileflows", digest: "sha256:e3b9435e5241f6bea790dce0d74d17c218139870373a3c87d56992e9bbd442bc",
		configTarget: "/app/Data", mediaTarget: "/media", containerPort: 5000, supportsUserMapping: true,
		sourceURL: "https://fileflows.com/docs/installation/docker/",
	},
}

func NewRuntimeCatalog(registry *services.Registry) (*RuntimeCatalog, error) {
	manifests := make(map[string]RuntimeManifest)
	for _, service := range registry.GetAllServices() {
		if service.WebUI == nil {
			continue
		}
		approved, exists := approvedImages[service.ID]
		if !exists {
			return nil, fmt.Errorf("application has no approved runtime image: %s", service.ID)
		}
		hostPort, err := strconv.Atoi(service.WebUI.Port)
		if err != nil {
			return nil, fmt.Errorf("invalid web UI port for %s: %w", service.ID, err)
		}
		containerPort := hostPort
		if approved.containerPort != 0 {
			containerPort = approved.containerPort
		}
		manifests[service.ID] = RuntimeManifest{
			ApplicationID: service.ID, Image: approved.repository + "@" + approved.digest,
			HostPort: hostPort, ContainerPort: containerPort,
			ConfigTarget: approved.configTarget, MediaTarget: approved.mediaTarget,
			SupportsUserMapping: approved.supportsUserMapping, SourceURL: approved.sourceURL,
			RequiresInit: approved.requiresInit,
		}
	}
	return &RuntimeCatalog{manifests: manifests}, nil
}

func (c *RuntimeCatalog) ApprovedImage(applicationID string) (string, error) {
	manifest, exists := c.manifests[applicationID]
	if !exists {
		return "", fmt.Errorf("application is not approved for installation: %s", applicationID)
	}
	return manifest.Image, nil
}

func (c *RuntimeCatalog) Attribution(applicationID string) (RuntimeAttribution, error) {
	manifest, exists := c.manifests[applicationID]
	if !exists {
		return RuntimeAttribution{}, fmt.Errorf("application is not approved for installation: %s", applicationID)
	}
	return RuntimeAttribution{
		ApprovedImage: manifest.Image,
		ImageSource:   manifest.SourceURL,
	}, nil
}

func (c *RuntimeCatalog) Resolve(
	applicationID string,
	rootPath string,
	options RuntimeOptions,
) (containerruntime.ContainerSpec, error) {
	manifest, exists := c.manifests[applicationID]
	if !exists {
		return containerruntime.ContainerSpec{}, fmt.Errorf("application is not approved for installation: %s", applicationID)
	}
	if !filepath.IsAbs(rootPath) {
		return containerruntime.ContainerSpec{}, fmt.Errorf("corsarr root path must be absolute")
	}
	environment := make(map[string]string)
	if options.Timezone != "" {
		environment["TZ"] = options.Timezone
	}
	if manifest.SupportsUserMapping && options.PUID > 0 && options.PGID > 0 {
		environment["PUID"] = strconv.Itoa(options.PUID)
		environment["PGID"] = strconv.Itoa(options.PGID)
		environment["UMASK"] = "002"
	}
	if applicationID == "qbittorrent" {
		environment["WEBUI_PORT"] = strconv.Itoa(manifest.ContainerPort)
	}

	exposure := containerruntime.ExposureLoopback
	if applicationID == "jellyfin" && options.AllowJellyfinLAN {
		exposure = containerruntime.ExposureLAN
	}

	return containerruntime.ContainerSpec{
		ApplicationID: applicationID,
		Image:         manifest.Image,
		Init:          manifest.RequiresInit,
		Ports: []containerruntime.PortBinding{{
			HostPort: manifest.HostPort, ContainerPort: manifest.ContainerPort,
			Protocol: containerruntime.ProtocolTCP, Exposure: exposure,
		}},
		Mounts: []containerruntime.BindMount{
			{HostPath: filepath.Join(rootPath, "config", applicationID), ContainerPath: manifest.ConfigTarget},
			{HostPath: filepath.Join(rootPath, "media"), ContainerPath: manifest.MediaTarget},
		},
		Environment: environment,
	}, nil
}
