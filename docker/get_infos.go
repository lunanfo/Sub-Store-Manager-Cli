package docker

import (
	"errors"
	"net"
	"sort"
	"strconv"
	"strings"

	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/go-connections/nat"
)

func GetAllContainers() []container.Summary {
	containers, err := dc.ContainerList(dcCtx, container.ListOptions{All: true})
	if err != nil {
		lib.PrintError("Failed to list containers:", err)
	}
	return containers
}

// splitImageRef 把镜像引用拆成名称和标签。
// 不能直接按 ":" 切分：带 registry 端口的引用（registry:5000/img:tag）会被切错，
// 而 repos:tag 的旧写法（ssm-backend:2.14.50）仍要正常工作。
func splitImageRef(ref string) (name string, tag string, ok bool) {
	colon := strings.LastIndex(ref, ":")
	slash := strings.LastIndex(ref, "/")
	if colon < 0 || colon < slash || colon == len(ref)-1 {
		return "", "", false
	}
	return ref[:colon], ref[colon+1:], true
}

// shortImageName 去掉 registry 和命名空间前缀，只保留仓库名，便于识别镜像类型。
func shortImageName(name string) string {
	if i := strings.LastIndex(name, "/"); i >= 0 {
		return name[i+1:]
	}
	return name
}

func GetSSMContainers() (fec []Container, bec []Container) {
	containers := GetAllContainers()

	// 遍历容器列表并解析镜像名称
	for _, c := range containers {
		if len(c.Names) == 0 {
			continue
		}

		imageName, version, ok := splitImageRef(c.Image)
		if !ok {
			continue
		}

		ssmContainer := Container{
			Name:            strings.TrimPrefix(c.Names[0], "/"),
			DockerContainer: c,
			ImageName:       imageName,
			Version:         version,
		}

		switch shortImageName(imageName) {
		case vars.DockerNameFE:
			ssmContainer.ContainerType = vars.ContainerTypeFE
			fec = append(fec, ssmContainer)
		case vars.DockerNameBE:
			ssmContainer.ContainerType = vars.ContainerTypeBE
			bec = append(bec, ssmContainer)
		}
	}
	return
}

func GetContainerByName(n string) (Container, bool) {
	// 检查是否存在名字为n的容器
	fel, bel := GetSSMContainers()

	for _, fec := range fel {
		if fec.Name == n {
			return fec, true
		}
	}

	for _, bec := range bel {
		if bec.Name == n {
			return bec, true
		}
	}

	return Container{}, false
}

// ContainerNameExists 检查宿主机上所有 Docker 容器中是否已存在指定名称（包括非 ssm 容器）。
func ContainerNameExists(name string) bool {
	return containerNameInList(GetAllContainers(), name)
}

func containerNameInList(containers []container.Summary, name string) bool {
	for _, c := range containers {
		for _, n := range c.Names {
			if strings.TrimPrefix(n, "/") == name {
				return true
			}
		}
	}
	return false
}

func isIPv4(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	return ip != nil && ip.To4() != nil
}

// selectPublishedPort 从容器端口列表中挑选已发布的端口映射，跳过未发布端口并优先选择 IPv4 绑定。
func selectPublishedPort(ports []container.Port) (PortInfo, bool) {
	var fallback *container.Port
	for i := range ports {
		p := &ports[i]
		if p.PublicPort == 0 {
			continue
		}
		if isIPv4(p.IP) {
			return PortInfo{
				HostIP:  p.IP,
				Public:  strconv.Itoa(int(p.PublicPort)),
				Private: strconv.Itoa(int(p.PrivatePort)),
				Type:    p.Type,
			}, true
		}
		if fallback == nil {
			fallback = p
		}
	}
	if fallback == nil {
		return PortInfo{}, false
	}
	return PortInfo{
		HostIP:  fallback.IP,
		Public:  strconv.Itoa(int(fallback.PublicPort)),
		Private: strconv.Itoa(int(fallback.PrivatePort)),
		Type:    fallback.Type,
	}, true
}

func (c *Container) GetPortInfo() (PortInfo, error) {
	var info PortInfo

	if c.DockerContainer.State != "running" {
		return info, errors.New("container not found or not running")
	}

	// host network 等模式下没有端口映射，这里必须判空，否则调用方会 panic
	info, ok := selectPublishedPort(c.DockerContainer.Ports)
	if !ok {
		return info, errors.New("container has no published ports")
	}
	return info, nil
}

func portInfoFromBindings(bindings nat.PortMap, containerType string) (PortInfo, error) {
	if len(bindings) == 0 {
		return PortInfo{}, errors.New("container has no configured port bindings")
	}

	preferredPort := nat.Port("3000/tcp")
	if containerType == vars.ContainerTypeFE {
		preferredPort = nat.Port("80/tcp")
	}

	keys := make([]nat.Port, 0, len(bindings))
	if _, ok := bindings[preferredPort]; ok {
		keys = append(keys, preferredPort)
	}
	var rest []string
	for k := range bindings {
		if k != preferredPort {
			rest = append(rest, string(k))
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		keys = append(keys, nat.Port(k))
	}

	for _, portKey := range keys {
		list := bindings[portKey]
		var fallback *nat.PortBinding
		for i := range list {
			b := &list[i]
			if b.HostPort == "" {
				continue
			}
			hostIP := b.HostIP
			if hostIP == "" {
				hostIP = "0.0.0.0"
			}
			if isIPv4(hostIP) {
				return PortInfo{
					HostIP:  hostIP,
					Public:  b.HostPort,
					Private: portKey.Port(),
					Type:    portKey.Proto(),
				}, nil
			}
			if fallback == nil {
				fallback = b
			}
		}
		if fallback != nil {
			hostIP := fallback.HostIP
			if hostIP == "" {
				hostIP = "0.0.0.0"
			}
			return PortInfo{
				HostIP:  hostIP,
				Public:  fallback.HostPort,
				Private: portKey.Port(),
				Type:    portKey.Proto(),
			}, nil
		}
	}

	return PortInfo{}, errors.New("container has no configured port bindings")
}

// GetConfiguredPortInfo 从容器配置中读取端口映射（适用于容器已停止的场景）。
func (c *Container) GetConfiguredPortInfo() (PortInfo, error) {
	inspect, err := dc.ContainerInspect(dcCtx, c.DockerContainer.ID)
	if err != nil {
		return PortInfo{}, err
	}
	if inspect.HostConfig == nil {
		return PortInfo{}, errors.New("container has no host config")
	}
	return portInfoFromBindings(inspect.HostConfig.PortBindings, c.ContainerType)
}

func resolveContainerNetwork(summary container.Summary) string {
	mode := summary.HostConfig.NetworkMode
	if mode != "" {
		if mode == "default" || mode == "bridge" {
			return ""
		}
		return mode
	}
	if summary.NetworkSettings == nil || len(summary.NetworkSettings.Networks) == 0 {
		return ""
	}
	names := make([]string, 0, len(summary.NetworkSettings.Networks))
	for name := range summary.NetworkSettings.Networks {
		if name != "" && name != "default" && name != "bridge" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return names[0]
}

// GetNetwork 返回容器连接的自定义网络名称，默认 bridge 网络返回空字符串。
func (c *Container) GetNetwork() string {
	return resolveContainerNetwork(c.DockerContainer)
}

func (c *Container) GetBackendPath() string {
	if c.ContainerType != vars.ContainerTypeBE {
		return ""
	}
	inspect, err := dc.ContainerInspect(dcCtx, c.DockerContainer.ID)
	if err != nil || inspect.Config == nil {
		return ""
	}
	prefix := vars.EnvBackendPath + "="
	for _, env := range inspect.Config.Env {
		if strings.HasPrefix(env, prefix) {
			return strings.TrimPrefix(env, prefix)
		}
	}
	return ""
}

// GetCustomEnv 获取容器的自定义环境变量（排除基础镜像默认环境变量及由 BackendPath 管理的变量）
func (c *Container) GetCustomEnv() []string {
	return c.getContainerEnv(false)
}

// GetDisplayEnv 获取用于展示的容器环境变量（排除基础镜像默认环境变量，保留路径与自定义变量）
func (c *Container) GetDisplayEnv() []string {
	return c.getContainerEnv(true)
}

func (c *Container) getContainerEnv(includeManaged bool) []string {
	inspect, err := dc.ContainerInspect(dcCtx, c.DockerContainer.ID)
	if err != nil || inspect.Config == nil {
		return nil
	}

	var baseEnvSet map[string]bool
	if imgInspect, imgErr := dc.ImageInspect(dcCtx, inspect.Image); imgErr == nil && imgInspect.Config != nil {
		baseEnvSet = make(map[string]bool, len(imgInspect.Config.Env))
		for _, e := range imgInspect.Config.Env {
			baseEnvSet[e] = true
		}
	}

	managedPathPrefix := vars.EnvBackendPath + "="
	managedRoutePrefix := vars.EnvBackendPrefix + "="
	var custom []string
	for _, env := range inspect.Config.Env {
		if !includeManaged && (strings.HasPrefix(env, managedPathPrefix) || strings.HasPrefix(env, managedRoutePrefix)) {
			continue
		}
		if baseEnvSet != nil {
			if baseEnvSet[env] {
				continue
			}
		} else if !strings.HasPrefix(env, "SUB_STORE_") {
			continue
		}
		custom = append(custom, env)
	}
	sort.Strings(custom)
	return custom
}
