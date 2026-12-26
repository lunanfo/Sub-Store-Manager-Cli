package cmd

import (
	"fmt"

	"sub-store-manager-cli/docker"
	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"

	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "create a new sub-store docker container",
	Run: func(cmd *cobra.Command, args []string) {
		newContainer(cmd)
	},
}

func init() {
	newCmd.Flags().StringVarP(&inputVersion, "version", "v", "", "The target version to launch of the sub-store")
	newCmd.Flags().StringVarP(&inputName, "name", "n", "", "The container name")
	newCmd.Flags().StringVarP(&inputPort, "port", "p", "", "The port to expose")
	newCmd.Flags().BoolVarP(&inputType, "interface", "i", false, "The target type to create a sub-store container")
	newCmd.Flags().StringVarP(&inputNetwork, "network", "", "", "The docker network to connect")
	newCmd.Flags().BoolVarP(&inputPrivate, "private", "", false,
		"Bind the container to 127.0.0.1 instead of 0.0.0.0 (default: enabled for backend, disabled for frontend)")
	newCmd.Flags().StringVarP(&inputBackendPath, "backend-path", "b", "",
		"The backend API path (SUB_STORE_FRONTEND_BACKEND_PATH). Auto-generates a random path if omitted; use \"/\" for root path")
	newCmd.Flags().StringArrayVarP(&inputEnvs, "env", "e", nil,
		"Additional container environment variables (KEY=VALUE), can be specified multiple times")
}

// resolvePrivate 决定容器绑定 127.0.0.1 还是 0.0.0.0。
// 未显式指定 --private 时按类型取默认：后端私有（数据不能裸奔），前端公开（UI 就是要被访问）。
// 显式传了 --private / --private=false 则以用户为准。
func resolvePrivate(containerType string, privateFlag bool, changed bool) bool {
	if changed {
		return privateFlag
	}
	return containerType == vars.ContainerTypeBE
}

func newContainer(cmd *cobra.Command) {
	lib.ValidateEnvEntries(inputEnvs)

	imageName, imageType := getType()
	customEnvs := inputEnvs
	backendPathInput := inputBackendPath
	if imageType == vars.ContainerTypeBE {
		if pathFromEnv, found, rest := lib.ExtractEnvKey(customEnvs, vars.EnvBackendPath); found {
			if backendPathInput == "" {
				backendPathInput = pathFromEnv
			}
			customEnvs = rest
		}
		_, _, customEnvs = lib.ExtractEnvKey(customEnvs, vars.EnvBackendPrefix)
	}

	networkName := inputNetwork
	if networkName == "bridge" || networkName == "default" {
		networkName = ""
	}

	c := docker.Container{
		ImageName:     imageName,
		ContainerType: imageType,
		Network:       networkName,
		Private:       resolvePrivate(imageType, inputPrivate, cmd.Flags().Changed("private")),
		Env:           lib.MergeEnv(nil, customEnvs),
	}

	if c.ContainerType == vars.ContainerTypeBE {
		c.BackendPath = lib.NormalizeBackendPath(backendPathInput)
	}

	// 检查是否已有同名容器（包含非 ssm 容器，避免白白下载和构建镜像）
	if inputName == "" {
		c.SetDefaultName()
	} else {
		c.Name = inputName
	}
	if docker.ContainerNameExists(c.Name) {
		lib.PrintError("A container with the same name already exists.", nil)
	}

	// 检查指定版本
	if inputVersion == "" {
		c.SetLatestVersion()
		fmt.Println("No version specified, using the latest version")
	} else {
		c.Version = inputVersion
		isValid := c.CheckVersionValid()
		if !isValid {
			lib.PrintError("The version is not valid.", nil)
		}
	}

	// 设置并校验端口（host / none 网络模式不使用端口映射）
	if c.Network != "host" && c.Network != "none" {
		if inputPort == "" {
			c.SetDefaultPort()
		} else {
			c.HostPort = inputPort
		}

		if !lib.ValidatePort(c.HostPort) {
			lib.PrintError("The port is not valid (expected 1-65535).", nil)
		}
		checkHost := ""
		if c.Private {
			checkHost = "127.0.0.1"
		}
		if portOk := lib.CheckPortOnHost(checkHost, c.HostPort); !portOk {
			lib.PrintError("The port is unavailable.", nil)
		}
	}

	if err := c.EnsureNetwork(); err != nil {
		lib.PrintError("Failed to prepare network:", err)
	}

	c.SetDockerfile()
	c.CreateImage()
	c.StartImage()
}
