package i18n

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed *.json
var I18nFS embed.FS

var Bundle *goi18n.Bundle

func InitI18n() {
	Bundle = goi18n.NewBundle(language.Chinese)
	Bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	// 自动加载 pkg/i18n 下的所有 JSON 文件
	var files []string
	err := fs.WalkDir(I18nFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(path) == ".json" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		log.Fatalf("failed to walk embed FS: %v", err)
	}

	// 遍历所有文件，优先使用 embed，失败则 fallback 到本地文件
	for _, f := range files {
		var data []byte
		data, err = I18nFS.ReadFile(f)
		if err != nil {
			// fallback 到本地文件（开发环境）
			localPath := filepath.Join("pkg", "i18n", f)
			data, err = os.ReadFile(localPath)
			if err != nil {
				log.Fatalf("failed to read %s: %v", localPath, err)
			}
		}

		if _, err := Bundle.ParseMessageFileBytes(data, f); err != nil {
			log.Fatalf("failed to parse %s: %v", f, err)
		}
	}

	log.Println("✅ i18n 文件已成功加载")
}

// NewLocalizer 创建本地化器
func NewLocalizer(lang string) *goi18n.Localizer {
	return goi18n.NewLocalizer(Bundle, lang)
}
