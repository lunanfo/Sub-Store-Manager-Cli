package cmd

import (
	"fmt"
	"strings"

	"sub-store-manager-cli/docker"
	"sub-store-manager-cli/vars"

	"github.com/fatih/color"
	"github.com/rodaine/table"
	"github.com/spf13/cobra"
)

var lsShowEnv bool

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "list all sub-store docker containers",
	Run: func(cmd *cobra.Command, args []string) {
		listAllSSMContainer()
	},
}

func init() {
	lsCmd.Flags().BoolVarP(&lsShowEnv, "env", "e", false, "Show container environment variables (including CORS allowed origins)")
}

func formatEnvBlock(name string, envs []string) string {
	if len(envs) == 0 {
		return ""
	}

	type kv struct {
		key string
		val string
	}
	items := make([]kv, 0, len(envs))
	maxKeyLen := 0
	for _, env := range envs {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		if len(parts[0]) > maxKeyLen {
			maxKeyLen = len(parts[0])
		}
		items = append(items, kv{key: parts[0], val: parts[1]})
	}
	if len(items) == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "[%s]\n", name)
	for _, item := range items {
		if item.key == "SUB_STORE_CORS_ALLOWED_ORIGINS" && strings.Contains(item.val, ",") {
			fmt.Fprintf(&b, "  %-*s =\n", maxKeyLen, item.key)
			for _, origin := range strings.Split(item.val, ",") {
				origin = strings.TrimSpace(origin)
				if origin != "" {
					fmt.Fprintf(&b, "    - %s\n", origin)
				}
			}
			continue
		}
		fmt.Fprintf(&b, "  %-*s = %s\n", maxKeyLen, item.key, item.val)
	}
	return b.String()
}

func listAllSSMContainer() {
	fel, bel := docker.GetSSMContainers()

	if len(fel) == 0 && len(bel) == 0 {
		fmt.Println("No Sub-Store Manager Docker Containers found")
		return
	}

	fmt.Println("Sub-Store Manager Docker Containers:")
	headerFmt := color.New(color.FgGreen, color.Underline).SprintfFunc()
	columnFmt := color.New(color.FgYellow).SprintfFunc()

	tbl := table.New("Type", "ID", "Version", "Ports", "Status", "Names", "Path")
	tbl.WithHeaderFormatter(headerFmt).WithFirstColumnFormatter(columnFmt)

	allContainers := append(fel, bel...)
	for _, c := range allContainers {
		var portStr string
		if p, e := c.GetPortInfo(); e != nil {
			portStr = "none"
		} else {
			portStr = fmt.Sprintf("%s:%s->%s/%s", p.HostIP, p.Public, p.Private, p.Type)
		}
		pathStr := "-"
		if c.ContainerType == vars.ContainerTypeBE {
			if bp := c.GetBackendPath(); bp != "" {
				pathStr = bp
			}
		}
		id := c.DockerContainer.ID
		if len(id) > 24 {
			id = id[:24]
		}
		tbl.AddRow(c.ContainerType, id, c.Version, portStr, c.DockerContainer.State, c.Name, pathStr)
	}

	tbl.Print()

	if lsShowEnv {
		fmt.Println("\nEnvironment Variables:")
		printed := false
		for _, c := range allContainers {
			block := formatEnvBlock(c.Name, c.GetDisplayEnv())
			if block != "" {
				fmt.Print(block)
				printed = true
			}
		}
		if !printed {
			fmt.Println("  (none)")
		}
	}
}
