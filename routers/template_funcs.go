package routers

import (
	"net/url"
	"path"
	"strings"

	beego "github.com/beego/beego/v2/server/web"
)

var imageExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
}

func registerTemplateFuncs(fileBaseURL, tokenBaseURL string) {
	_ = beego.AddFuncMap("imageURL", func(name string) string {
		return buildImageURL(name, fileBaseURL, tokenBaseURL)
	})
}

func buildImageURL(name, fileBaseURL, tokenBaseURL string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return ""
	case strings.HasPrefix(name, "http://"), strings.HasPrefix(name, "https://"):
		return name
	case imageExtensions[strings.ToLower(path.Ext(name))]:
		return fileBaseURL + "/" + url.PathEscape(name)
	default:
		return tokenBaseURL + "/" + url.PathEscape(name)
	}
}
