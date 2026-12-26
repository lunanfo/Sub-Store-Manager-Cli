package docker

import (
	"fmt"
	"os"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
)

// StartWithError 启动容器并返回错误
func (c *Container) StartWithError() error {
	fmt.Printf("Start container %s...\n", c.Name)

	err := dc.ContainerStart(dcCtx, c.DockerContainer.ID, container.StartOptions{})
	if err != nil {
		return err
	}

	fmt.Println("Container started successfully.")
	return nil
}

// Start 启动容器
func (c *Container) Start() {
	if err := c.StartWithError(); err != nil {
		fmt.Println("Failed to start container: ", err)
		os.Exit(1)
	}
}

// StopWithError 停止容器并返回错误
func (c *Container) StopWithError() error {
	fmt.Printf("Stop container %s...\n", c.Name)

	err := dc.ContainerStop(dcCtx, c.DockerContainer.ID, container.StopOptions{})
	if err != nil {
		return err
	}

	fmt.Println("Container stopped successfully.")
	return nil
}

// Stop 停止容器
func (c *Container) Stop() {
	if err := c.StopWithError(); err != nil {
		fmt.Println("Failed to stop container: ", err)
		os.Exit(1)
	}
}

// Rename 重命名容器
func (c *Container) Rename(newName string) error {
	return dc.ContainerRename(dcCtx, c.DockerContainer.ID, newName)
}

// DeleteWithError 删除容器并返回错误
func (c *Container) DeleteWithError() error {
	fmt.Printf("Delete container %s...\n", c.Name)

	err := dc.ContainerRemove(dcCtx, c.DockerContainer.ID, container.RemoveOptions{Force: true})
	if err != nil {
		return err
	}

	fmt.Println("Container deleted successfully.")
	return nil
}

// Delete 删除容器
func (c *Container) Delete() {
	if err := c.DeleteWithError(); err != nil {
		fmt.Println("Failed to delete container: ", err)
		os.Exit(1)
	}
}

// DeleteImage 删除镜像
func (c *Container) DeleteImage() error {
	fmt.Printf("Delete image %s...\n", c.ImageName)

	_, err := dc.ImageRemove(dcCtx, c.DockerContainer.ImageID, image.RemoveOptions{Force: false, PruneChildren: true})
	if err != nil {
		return err
	}

	fmt.Println("Image deleted successfully.")
	return nil
}
