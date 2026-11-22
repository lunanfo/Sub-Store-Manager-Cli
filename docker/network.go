package docker

import (
	"fmt"

	"github.com/docker/docker/api/types/network"
)

func (c *Container) networkIsExist() (network.Summary, error) {
	fmt.Println("Checking network if exist...")
	networks, err := dc.NetworkList(dcCtx, network.ListOptions{})
	if err != nil {
		return network.Summary{}, err
	}

	for _, n := range networks {
		if n.Name == c.Network {
			return n, nil
		}
	}

	return network.Summary{}, nil
}

func (c *Container) createNetwork() (string, error) {
	fmt.Println("Creating network...")
	net, err := dc.NetworkCreate(dcCtx, c.Network, network.CreateOptions{
		Driver: "bridge",
	})
	if err != nil {
		return "", err
	}

	return net.ID, nil
}

func (c *Container) GetNetworkID() (string, error) {
	fmt.Println("Getting network ID...")

	net, err := c.networkIsExist()
	if err != nil {
		fmt.Println("Failed to get network:", err)
		return "", err
	}

	if net.ID == "" {
		fmt.Println("Network not exist, creating...")
		id, err := c.createNetwork()
		if err != nil {
			fmt.Println("Failed to create network:", err)
			return "", err
		}
		return id, nil
	}

	fmt.Println("Network exist, using...")
	return net.ID, nil
}
