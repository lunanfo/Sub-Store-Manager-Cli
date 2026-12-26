package docker

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"

	"github.com/docker/docker/api/types/build"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/go-connections/nat"
)

// createImageFromPath 从指定路径创建镜像，并在结束后清理临时 tar 与构建目录
func createImageFromPath(c *Container, bPath string) {
	tmpFile, err := os.CreateTemp(filepath.Dir(bPath), "ssm-build-*.tar")
	if err != nil {
		_ = os.RemoveAll(bPath)
		lib.PrintError("Failed to create temp tar file:", err)
	}
	tPath := tmpFile.Name()
	_ = tmpFile.Close()

	cleanup := func() {
		_ = os.Remove(tPath)
		_ = os.RemoveAll(bPath)
	}

	if err := lib.CreateTarArchive(bPath, tPath); err != nil {
		cleanup()
		lib.PrintError("Failed to create tar archive:", err)
	}

	tarFile, err := os.Open(tPath)
	if err != nil {
		cleanup()
		lib.PrintError("Failed to open tar file:", err)
	}

	buildErr := c.buildImage(tarFile)
	_ = tarFile.Close()
	cleanup()
	if buildErr != nil {
		lib.PrintError("Failed to build image:", buildErr)
	}
}

// CreateFEImage 创建前端镜像
func createFEImage(c *Container) {
	buildDir := filepath.Join(vars.FEFileDir, c.Version)

	// 下载对应版本前端程序文件并写入内置 nginx 配置
	dist := filepath.Join(buildDir, "dist.zip")
	if err := lib.DownloadFileWithError(fmt.Sprintf("https://github.com/sub-store-org/Sub-Store-Front-End/releases/download/%s/dist.zip", url.PathEscape(c.Version)), dist); err != nil {
		_ = os.RemoveAll(buildDir)
		lib.PrintError("Failed to download file:", err)
	}
	nginxConf := filepath.Join(buildDir, "nginx.conf")
	if err := os.WriteFile(nginxConf, []byte(FrontendNginxConf), 0644); err != nil {
		_ = os.RemoveAll(buildDir)
		lib.PrintError("Failed to write nginx.conf:", err)
	}
	fmt.Println("Files downloaded successfully.")

	createImageFromPath(c, buildDir)
}

// CreateBEImage 创建后端镜像
func createBEImage(c *Container) {
	buildDir := filepath.Join(vars.BEFileDir, c.Version)

	minFile := filepath.Join(buildDir, "sub-store.bundle.js")
	if err := lib.DownloadFileWithError(fmt.Sprintf("https://github.com/sub-store-org/Sub-Store/releases/download/%s/sub-store.bundle.js", url.PathEscape(c.Version)), minFile); err != nil {
		_ = os.RemoveAll(buildDir)
		lib.PrintError("Failed to download file:", err)
	}

	fmt.Println("Files downloaded successfully.")
	createImageFromPath(c, buildDir)
}

// CreateImage 创建镜像
func (c *Container) CreateImage() {
	fmt.Println("Start building docker image, please waiting...")

	if c.ImageName == "" || c.Version == "" {
		lib.PrintError("ImageName or Version is empty.", nil)
	}

	if c.DockerfileStr == "" {
		lib.PrintError("Not provide Dockerfile, please check.", nil)
	}

	writeDockerfileToOS(c.DockerfileStr, c.ContainerType, c.Version)
	switch c.ContainerType {
	case vars.ContainerTypeFE:
		createFEImage(c)
	case vars.ContainerTypeBE:
		createBEImage(c)
	default:
		lib.PrintError("Not support container type.", nil)
	}
}

func (c *Container) imageBuildOptions(tar *os.File) build.ImageBuildOptions {
	return build.ImageBuildOptions{
		Context:     tar,
		Dockerfile:  "Dockerfile",
		Tags:        []string{c.ImageName + ":" + c.Version},
		Remove:      true,
		ForceRemove: true,
	}
}

func (c *Container) buildImage(tar *os.File) error {
	// 构建镜像
	buildOptions := c.imageBuildOptions(tar)

	buildResponse, err := dc.ImageBuild(dcCtx, buildOptions.Context, buildOptions)
	if err != nil {
		return err
	}
	defer buildResponse.Body.Close()

	// 解析构建输出；若构建流返回 error 则立即返回错误，避免后续误删旧容器
	if err := parseDockerBuildOutput(buildResponse.Body, os.Stdout); err != nil {
		return err
	}

	fmt.Println("Docker image build successfully.")
	return nil
}

func isSpecialNetworkMode(netName string) bool {
	return netName == "host" || netName == "none"
}

// EnsureNetwork 确保目标自定义网络存在；默认 bridge、host、none 模式直接跳过，同一网络不重复检查。
func (c *Container) EnsureNetwork() error {
	if c.Network == "" || isSpecialNetworkMode(c.Network) || c.ensuredNetwork == c.Network {
		return nil
	}
	if _, err := c.GetNetworkID(); err != nil {
		return err
	}
	c.ensuredNetwork = c.Network
	return nil
}

func buildContainerConfigs(c *Container) (*container.Config, *container.HostConfig, *network.NetworkingConfig) {
	containerConfig := &container.Config{
		Image: c.ImageName + ":" + c.Version,
	}

	hostConfig := &container.HostConfig{
		RestartPolicy: container.RestartPolicy{
			Name: "unless-stopped",
		},
	}

	networkConfig := &network.NetworkingConfig{}
	specialNet := isSpecialNetworkMode(c.Network)
	if specialNet {
		hostConfig.NetworkMode = container.NetworkMode(c.Network)
	} else if c.Network != "" {
		networkConfig = &network.NetworkingConfig{
			EndpointsConfig: map[string]*network.EndpointSettings{
				c.Network: {},
			},
		}
	}

	hostIP := "0.0.0.0"
	if c.Private {
		hostIP = "127.0.0.1"
	}
	switch c.ContainerType {
	case vars.ContainerTypeFE:
		if len(c.Env) > 0 {
			containerConfig.Env = append(containerConfig.Env, c.Env...)
		}
		if !specialNet {
			hostConfig.PortBindings = nat.PortMap{
				"80/tcp": []nat.PortBinding{
					{
						HostIP:   hostIP,
						HostPort: c.HostPort,
					},
				},
			}
		}
	case vars.ContainerTypeBE:
		env := append([]string{}, c.Env...)
		if c.BackendPath != "" {
			env = lib.MergeEnv(env, []string{fmt.Sprintf("%s=%s", vars.EnvBackendPath, c.BackendPath)})
			if c.BackendPath != "/" {
				env = lib.MergeEnv(env, []string{fmt.Sprintf("%s=true", vars.EnvBackendPrefix)})
			}
		}
		containerConfig.Env = env
		configDir := filepath.Join(vars.ConfigDir, c.Name)
		hostConfig.Binds = append(hostConfig.Binds, configDir+":/app/config")
		if !specialNet {
			hostConfig.PortBindings = nat.PortMap{
				"3000/tcp": []nat.PortBinding{
					{
						HostIP:   hostIP,
						HostPort: c.HostPort,
					},
				},
			}
		}
	}

	return containerConfig, hostConfig, networkConfig
}

// StartImageWithError 创建并启动容器，失败时返回错误而不直接退出进程（便于 update 回滚）。
func (c *Container) StartImageWithError() error {
	fmt.Println("Start container...")

	if err := c.EnsureNetwork(); err != nil {
		return fmt.Errorf("failed to ensure network %q: %w", c.Network, err)
	}

	if c.ContainerType == vars.ContainerTypeBE {
		configDir := filepath.Join(vars.ConfigDir, c.Name)
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return fmt.Errorf("failed to create config directory %q: %w", configDir, err)
		}
	}

	containerConfig, hostConfig, networkConfig := buildContainerConfigs(c)

	resp, err := dc.ContainerCreate(dcCtx, containerConfig, hostConfig, networkConfig, nil, c.Name)
	if err != nil {
		return fmt.Errorf("failed to create container: %w", err)
	}

	// 启动容器
	if err := dc.ContainerStart(dcCtx, resp.ID, container.StartOptions{}); err != nil {
		if rmErr := dc.ContainerRemove(dcCtx, resp.ID, container.RemoveOptions{Force: true}); rmErr != nil {
			return fmt.Errorf("failed to start container: %w (also failed to remove created container: %v)", err, rmErr)
		}
		return fmt.Errorf("failed to start container: %w", err)
	}

	fmt.Println("Container started successfully. You can use `ssm ls` to view the container status.")
	if c.ContainerType == vars.ContainerTypeBE && c.BackendPath != "" {
		fmt.Printf("Backend API Path (%s): %s\n", vars.EnvBackendPath, c.BackendPath)
	}
	for _, env := range c.Env {
		fmt.Printf("Custom Env: %s\n", env)
	}
	return nil
}

func (c *Container) StartImage() {
	if err := c.StartImageWithError(); err != nil {
		lib.PrintError("Failed to start container:", err)
	}
}
