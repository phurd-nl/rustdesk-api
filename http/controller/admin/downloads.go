package admin

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/global"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
)

type Downloads struct {
}

// DownloadItem 下载文件元数据
type DownloadItem struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
}

// platformFromExt 根据文件扩展名推断平台
func platformFromExt(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".deb", ".appimage":
		return "Linux"
	case ".exe", ".msi":
		return "Windows"
	case ".dmg", ".pkg":
		return "macOS"
	case ".apk":
		return "Android"
	default:
		return "Other"
	}
}

// List 下载列表
// @Tags 下载
// @Summary 下载列表
// @Description 列出可下载的客户端安装包
// @Accept  json
// @Produce  json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/downloads/list [get]
// @Security token
func (ct *Downloads) List(c *gin.Context) {
	dir := global.Config.Downloads.Path
	list := make([]*DownloadItem, 0)

	entries, err := os.ReadDir(dir)
	if err != nil {
		// Missing/unreadable directory is not an error; return empty list.
		response.Success(c, gin.H{"list": list})
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		list = append(list, &DownloadItem{
			Name:     entry.Name(),
			Platform: platformFromExt(entry.Name()),
			Size:     info.Size(),
			Modified: info.ModTime().Unix(),
		})
	}

	response.Success(c, gin.H{"list": list})
}

// Download 下载文件
// @Tags 下载
// @Summary 下载文件
// @Description 下载指定的客户端安装包
// @Accept  json
// @Produce  octet-stream
// @Param name path string true "文件名"
// @Success 200 {file} file
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /admin/downloads/file/{name} [get]
// @Security token
func (ct *Downloads) Download(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		name = c.Query("name")
	}

	// Path-traversal protection: strip to base name and reject anything that
	// differs from the raw input or contains path separators.
	cleanedName := filepath.Base(name)
	if cleanedName != name ||
		strings.ContainsRune(name, '/') ||
		strings.ContainsRune(name, '\\') ||
		cleanedName == "." || cleanedName == ".." || cleanedName == "" {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}

	// Resolve the configured base dir to an absolute path.
	baseDir, err := filepath.Abs(global.Config.Downloads.Path)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}

	// Build the target path from the cleaned name only, then confirm it still
	// lives under the base directory.
	fullPath, err := filepath.Abs(filepath.Join(baseDir, cleanedName))
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	if fullPath != filepath.Join(baseDir, cleanedName) ||
		!strings.HasPrefix(fullPath, baseDir+string(os.PathSeparator)) {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}

	info, err := os.Stat(fullPath)
	if err != nil || !info.Mode().IsRegular() {
		response.Fail(c, 404, response.TranslateMsg(c, "ItemNotFound"))
		return
	}

	c.FileAttachment(fullPath, cleanedName)
}
