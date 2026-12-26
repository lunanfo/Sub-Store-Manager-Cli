package cmd

import (
	"fmt"
	"time"

	"sub-store-manager-cli/docker"
	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"

	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "update a sub-store docker container",
	Run: func(cmd *cobra.Command, args []string) {
		updateContainer(cmd)
	},
}

func init() {
	updateCmd.Flags().StringVarP(&inputVersion, "version", "v", "", "The target version to update")
	updateCmd.Flags().StringVarP(&inputName, "name", "n", "", "The target sub-store container name to update")
	updateCmd.Flags().StringVarP(&inputNetwork, "network", "", "",
		"Override docker network (preserves existing network if omitted; use \"\" or \"bridge\" for default bridge)")
	updateCmd.Flags().BoolVarP(&inputPrivate, "private", "", false,
		"Override HostIP binding (127.0.0.1 if true, 0.0.0.0 if false; preserves existing binding if omitted)")
	updateCmd.Flags().StringVarP(&inputBackendPath, "backend-path", "b", "",
		"Set or override SUB_STORE_FRONTEND_BACKEND_PATH (use \"auto\" to generate a new random path, \"/\" for root path)")
	updateCmd.Flags().StringArrayVarP(&inputEnvs, "env", "e", nil,
		"Set or override container environment variables (KEY=VALUE; use KEY= to unset), can be specified multiple times")
}

func resolveUpdateNetwork(oldNetwork string, networkFlag string, changed bool) string {
	if !changed {
		return oldNetwork
	}
	if networkFlag == "bridge" || networkFlag == "default" {
		return ""
	}
	return networkFlag
}

func replaceContainer(oldContainer *docker.Container, newContainer *docker.Container, versionChanged bool) error {
	wasRunning := oldContainer.DockerContainer.State == "running"
	if wasRunning {
		if err := oldContainer.StopWithError(); err != nil {
			return fmt.Errorf("failed to stop existing container: %w", err)
		}
	}

	backupName := fmt.Sprintf("%s-ssm-backup-%d", oldContainer.Name, time.Now().UnixNano())
	if err := oldContainer.Rename(backupName); err != nil {
		if wasRunning {
			_ = oldContainer.StartWithError()
		}
		return fmt.Errorf("failed to rename existing container for rollback: %w", err)
	}

	if err := newContainer.StartImageWithError(); err != nil {
		lib.PrintInfo("Rolling back to previous container...")
		if rbErr := oldContainer.Rename(oldContainer.Name); rbErr != nil {
			return fmt.Errorf("%w (rollback rename failed: %v; backup container kept as %s)", err, rbErr, backupName)
		}
		if wasRunning {
			if startErr := oldContainer.StartWithError(); startErr != nil {
				return fmt.Errorf("%w (rollback restart failed: %v)", err, startErr)
			}
		}
		return err
	}

	if err := oldContainer.DeleteWithError(); err != nil {
		lib.PrintInfo("Warning: failed to remove backup container " + backupName + ": " + err.Error())
	}
	if versionChanged {
		if err := oldContainer.DeleteImage(); err != nil {
			lib.PrintInfo("Warning: failed to delete old image (it may still be in use by another container): " + err.Error())
		}
	}
	return nil
}

func updateContainer(cmd *cobra.Command) {
	lib.ValidateEnvEntries(inputEnvs)

	name := inputName
	if name == "" {
		name = vars.DockerNameBE
	}

	oldContainer, isExist := docker.GetContainerByName(name)
	if !isExist {
		lib.PrintError("The container does not exist.", nil)
	}

	c := docker.Container{
		Name:          name,
		ImageName:     oldContainer.ImageName,
		ContainerType: oldContainer.ContainerType,
		HostPort:      oldContainer.HostPort,
		Version:       inputVersion,
	}

	// 检查指定版本
	if inputVersion == "" {
		c.SetLatestVersion()
		fmt.Println("No version specified, using the latest version")
	} else {
		isValid := c.CheckVersionValid()
		if !isValid {
			lib.PrintError("The version is not valid.", nil)
		}
	}

	// 继承旧容器的自定义网络，或按用户显式传入的 --network 覆盖
	oldNetwork := oldContainer.GetNetwork()
	c.Network = resolveUpdateNetwork(oldNetwork, inputNetwork, cmd.Flags().Changed("network"))
	oldSpecialNet := oldNetwork == "host" || oldNetwork == "none"
	newSpecialNet := c.Network == "host" || c.Network == "none"

	// 获取旧容器的端口信息与绑定 HostIP（容器已停止时回退读取容器配置；host/none 模式无端口映射）
	oldPrivate := c.ContainerType == vars.ContainerTypeBE
	if !newSpecialNet {
		p, err := oldContainer.GetPortInfo()
		if err != nil {
			p, err = oldContainer.GetConfiguredPortInfo()
		}
		if err != nil {
			if oldSpecialNet {
				c.SetDefaultPort()
			} else {
				lib.PrintError("Failed to get port info:", err)
			}
		} else {
			c.HostPort = p.Public
			oldPrivate = p.HostIP == "127.0.0.1" || p.HostIP == "::1"
		}
	}
	c.Private = oldPrivate
	if cmd.Flags().Changed("private") {
		c.Private = inputPrivate
	}

	// 处理自定义环境变量（继承旧容器并合并新传入项）
	customEnvOverrides := inputEnvs
	backendPathInput := inputBackendPath
	if c.ContainerType == vars.ContainerTypeBE {
		if pathFromEnv, found, rest := lib.ExtractEnvKey(customEnvOverrides, vars.EnvBackendPath); found {
			if backendPathInput == "" {
				if pathFromEnv == "" {
					lib.PrintInfo("Ignoring empty " + vars.EnvBackendPath + " from -e (use `--backend-path /` for root path or `--backend-path auto` for a random path)")
				} else {
					backendPathInput = pathFromEnv
				}
			}
			customEnvOverrides = rest
		}
		_, _, customEnvOverrides = lib.ExtractEnvKey(customEnvOverrides, vars.EnvBackendPrefix)
	}
	oldCustomEnv := oldContainer.GetCustomEnv()
	c.Env = lib.MergeEnv(oldCustomEnv, customEnvOverrides)

	// 处理后端 SUB_STORE_FRONTEND_BACKEND_PATH
	oldBackendPath := oldContainer.GetBackendPath()
	if c.ContainerType == vars.ContainerTypeBE {
		if backendPathInput != "" {
			c.BackendPath = lib.NormalizeBackendPath(backendPathInput)
		} else if oldBackendPath != "" {
			c.BackendPath = oldBackendPath
		} else {
			c.BackendPath = lib.GenerateBackendPath()
			lib.PrintInfo("No SUB_STORE_FRONTEND_BACKEND_PATH found on existing container, generated a random path: " + c.BackendPath + " (use `--backend-path /` to keep root path)")
		}
	}

	versionChanged := oldContainer.Version != c.Version
	backendPathChanged := c.ContainerType == vars.ContainerTypeBE && oldBackendPath != c.BackendPath
	privateChanged := !newSpecialNet && oldPrivate != c.Private
	networkChanged := oldNetwork != c.Network
	envChanged := !lib.EnvEqual(oldCustomEnv, c.Env)

	// 如果当前运行的版本与配置均未变化，则不更新
	if !versionChanged && !backendPathChanged && !privateChanged && !networkChanged && !envChanged {
		lib.PrintInfo("The current version is the target version, no need to update.")
		return
	}

	// 停删旧容器前先确保目标网络就绪，避免网络异常导致旧容器已被停删
	if err := c.EnsureNetwork(); err != nil {
		lib.PrintError("Failed to prepare network:", err)
	}

	if versionChanged {
		c.SetDockerfile()
		c.CreateImage()
	}

	if err := replaceContainer(&oldContainer, &c, versionChanged); err != nil {
		lib.PrintError("Failed to update container:", err)
	}
}
