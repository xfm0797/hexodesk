package core

import (
	"strconv"
)

// GenerateArgs 返回 hexo generate 的参数。
func GenerateArgs() []string { return []string{"generate"} }

// ServerArgs 返回 hexo server 的参数，监听所有网卡以便预览。
func ServerArgs(port int) []string {
	if port <= 0 {
		port = 4000
	}
	return []string{"server", "-p", strconv.Itoa(port)}
}

// DeployArgs 返回 hexo deploy 的参数。
func DeployArgs() []string { return []string{"deploy"} }

// CleanArgs 返回 hexo clean 的参数。
func CleanArgs() []string { return []string{"clean"} }

// PublishArgs 返回 hexo publish 的参数。
func PublishArgs(title string) []string { return []string{"publish", title} }

// HexoForSite 返回站点可用的 hexo 可执行文件；优先使用站点本地安装版本。
func HexoForSite(sitePath string) (string, error) {
	return FindHexoBinary(sitePath)
}
