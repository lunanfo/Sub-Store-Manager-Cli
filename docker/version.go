package docker

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"sub-store-manager-cli/lib"
	"sub-store-manager-cli/vars"
)

// githubAPIBase 抽出来便于测试替换，生产环境保持官方地址。
var githubAPIBase = "https://api.github.com"

type ReleaseInfo struct {
	Url         string    `json:"url"`
	AssetsUrl   string    `json:"assets_url"`
	UploadUrl   string    `json:"upload_url"`
	HtmlUrl     string    `json:"html_url"`
	Id          int       `json:"id"`
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	PublishedAt time.Time `json:"published_at"`
	Body        string    `json:"body"`
}

func (c *Container) repoPath() string {
	switch c.ContainerType {
	case vars.ContainerTypeFE:
		return "/repos/sub-store-org/Sub-Store-Front-End"
	default:
		return "/repos/sub-store-org/Sub-Store"
	}
}

func (c *Container) fetchLatestVersion() (string, error) {
	var info ReleaseInfo
	resp, err := lib.HC.R().SetResult(&info).Get(githubAPIBase + c.repoPath() + "/releases/latest")
	if err != nil {
		return "", err
	}
	if resp.IsError() {
		return "", fmt.Errorf("GitHub API returned %s", resp.Status())
	}
	if info.TagName == "" {
		return "", fmt.Errorf("no versions found")
	}
	return info.TagName, nil
}

func (c *Container) SetLatestVersion() {
	version, err := c.fetchLatestVersion()
	if err != nil {
		lib.PrintError("Failed to get latest version:", err)
	}
	c.Version = version
}

func (c *Container) checkVersionValid() (bool, error) {
	resp, err := lib.HC.R().Get(fmt.Sprintf(
		"%s%s/releases/tags/%s", githubAPIBase, c.repoPath(), url.PathEscape(c.Version)))
	if err != nil {
		return false, err
	}
	switch resp.StatusCode() {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("GitHub API returned %s", resp.Status())
	}
}

// CheckVersionValid 按 tag 精确查询，而不是遍历 release 列表。
// 列表接口默认只返回 30 条（本仓库 BE 已有 1000+ 个 release），
// 遍历会导致回退到较老版本时被误判为 "版本不存在"。
func (c *Container) CheckVersionValid() bool {
	valid, err := c.checkVersionValid()
	if err != nil {
		lib.PrintError("Failed to check version:", err)
	}
	return valid
}
