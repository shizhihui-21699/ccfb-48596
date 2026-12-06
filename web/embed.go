// Package web 嵌入 Vue 构建产物（web/dist），由 Go 服务直接提供页面。
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// DistFS 返回以 dist 为根的文件系统。
func DistFS() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
