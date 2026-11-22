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

func (c *Container) getVersionInfos() (json []ReleaseInfo) {
	_, err := lib.HC.R().SetResult(&json).Get(githubAPIBase + c.repoPath() + "/releases?per_page=100")
	if err != nil {
		lib.PrintError("Failed to get versions info:", err)
	}
	return
}

func (c *Container) getVersionStrs() (v []string) {
	for _, info := range c.getVersionInfos() {
		v = append(v, info.TagName)
	}
	return
}

func (c *Container) SetLatestVersion() {
	versions := c.getVersionStrs()
	if len(versions) == 0 {
		lib.PrintError("no versions found", nil)
	}
	c.Version = versions[0]
}

// CheckVersionValid 按 tag 精确查询，而不是遍历 release 列表。
// 列表接口默认只返回 30 条（本仓库 BE 已有 1000+ 个 release），
// 遍历会导致回退到较老版本时被误判为 "版本不存在"。
func (c *Container) CheckVersionValid() bool {
	resp, err := lib.HC.R().Get(fmt.Sprintf(
		"%s%s/releases/tags/%s", githubAPIBase, c.repoPath(), url.PathEscape(c.Version)))
	if err != nil {
		lib.PrintError("Failed to check version:", err)
	}
	return resp.StatusCode() == http.StatusOK
}
