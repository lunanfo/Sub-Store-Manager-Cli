package docker

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"

	"github.com/docker/docker/api/types/container"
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
	// 检查是否存在正在运行的名字为n的容器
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

func (c *Container) GetPortInfo() (PortInfo, error) {
	var info PortInfo

	if c.DockerContainer.State != "running" {
		return info, errors.New("container not found or not running")
	}

	// host network 等模式下没有端口映射，这里必须判空，否则调用方会 panic
	if len(c.DockerContainer.Ports) == 0 {
		return info, errors.New("container has no published ports")
	}

	p := c.DockerContainer.Ports[0]
	info.HostIP = p.IP
	info.Public = strconv.Itoa(int(p.PublicPort))
	info.Private = strconv.Itoa(int(p.PrivatePort))
	info.Type = p.Type
	return info, nil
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
