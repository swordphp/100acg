// Command importWorks 导入「社团事务」节点下的社员作品与历史公告。
// 作品按标题+作者幂等写入,图片上传七牛后替换为 CDN 地址;公告按标题幂等写入。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	lib "happyblog/library"
	"happyblog/models"
)

type workSeed struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Type        string   `json:"type"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	Images      []string `json:"images"`
	VideoURL    string   `json:"videoUrl"`
	Created     string   `json:"created"`
}

type noticeSeed struct {
	Key     string   `json:"key"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Content string   `json:"content"`
	Cover   string   `json:"cover"`
	Images  []string `json:"images"`
	Created string   `json:"created"`
}

type dataFile struct {
	Works   []workSeed   `json:"works"`
	Notices []noticeSeed `json:"notices"`
}

const cstOffset = 8 * 3600

func parseTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	loc := time.FixedZone("CST", cstOffset)
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return &t
		}
	}
	log.Fatalf("bad time %q", s)
	return nil
}

func main() {
	dataPath := flag.String("data", "works.json", "works json")
	uploadDir := flag.String("upload-dir", "", "flat dir with webp files referenced by the json")
	onlyNotice := flag.Bool("only-notice", false, "only import notices")
	onlyWork := flag.Bool("only-work", false, "only import works")
	flag.Parse()

	raw, err := os.ReadFile(*dataPath)
	if err != nil {
		log.Fatalf("read data: %v", err)
	}
	var data dataFile
	if err := json.Unmarshal(raw, &data); err != nil {
		log.Fatalf("parse data: %v", err)
	}

	conf, err := lib.LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := models.Connect(conf); err != nil {
		log.Fatalf("connect db: %v", err)
	}

	cdnBase := ""
	urls := map[string]string{}
	if *uploadDir != "" {
		localConf := make(map[string]string, len(conf))
		for k, v := range conf {
			localConf[k] = v
		}
		localConf["qiniuoss.pathto"] = ""
		lib.ConfigureStorage(localConf)
		if !lib.QiNiuUploader.Configured() {
			log.Fatalf("qiniu is not configured")
		}
		cdnBase = localConf["fileviewurlpre"]
		if cdnBase == "" {
			log.Fatalf("fileviewurlpre is empty")
		}
		if !strings.HasSuffix(cdnBase, "/") {
			cdnBase += "/"
		}
	}

	upload := func(prefix, name string) string {
		if name == "" {
			return ""
		}
		if u, ok := urls[name]; ok {
			return u
		}
		if *uploadDir == "" {
			log.Fatalf("image %q needs -upload-dir", name)
		}
		bin, err := os.ReadFile(filepath.Join(*uploadDir, name))
		if err != nil {
			log.Fatalf("read %s: %v", name, err)
		}
		key, err := lib.QiNiuUploader.UpLoadFile(prefix+name, bin, int64(len(bin)))
		if err != nil {
			log.Fatalf("upload %s: %v", name, err)
		}
		urls[name] = cdnBase + key
		fmt.Println("uploaded", name, "->", urls[name])
		return urls[name]
	}

	mdImgRe := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
	rewriteContent := func(content string) string {
		return mdImgRe.ReplaceAllStringFunc(content, func(m string) string {
			sub := mdImgRe.FindStringSubmatch(m)
			if len(sub) != 3 {
				return m
			}
			src := strings.TrimSpace(sub[2])
			if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
				return m
			}
			return "![" + sub[1] + "](" + upload("notice/legacy/", src) + ")"
		})
	}

	now := time.Now()
	if !*onlyNotice {
		for _, w := range data.Works {
			created := parseTime(w.Created)
			if created == nil {
				created = &now
			}
			images := make([]string, 0, len(w.Images))
			for _, img := range w.Images {
				if u := upload("works/legacy/", img); u != "" {
					images = append(images, u)
				}
			}
			row := models.Work{
				Title:       w.Title,
				Type:        models.NormalizeWorkType(w.Type),
				Description: w.Description,
				Cover:       upload("works/legacy/", w.Cover),
				VideoUrl:    w.VideoURL,
				Images:      images,
				AuthorName:  w.Author,
				Status:      models.WorkStatusApproved,
				ReviewTime:  created,
				CreateTime:  *created,
				UpdateTime:  *created,
			}
			var existing models.Work
			models.ConnInstance.Where("title = ? AND authorName = ?", w.Title, w.Author).First(&existing)
			if existing.Id == 0 {
				if err := models.ConnInstance.Create(&row).Error; err != nil {
					log.Fatalf("create work %s: %v", w.Title, err)
				}
				fmt.Println("created work", row.Id, w.Title, w.Type)
			} else {
				// 用结构体更新,Images 这类 serializer 字段才会按下标列正确序列化
				update := models.Work{
					Type:        row.Type,
					Description: row.Description,
					Cover:       row.Cover,
					VideoUrl:    row.VideoUrl,
					Images:      row.Images,
					AuthorName:  row.AuthorName,
					Status:      models.WorkStatusApproved,
					ReviewTime:  created,
					UpdateTime:  time.Now(),
				}
				err := models.ConnInstance.Model(&models.Work{}).Where("id = ?", existing.Id).
					Select("type", "description", "cover", "videoUrl", "images", "authorName", "status", "reviewTime", "updateTime").
					Updates(&update).Error
				if err != nil {
					log.Fatalf("update work %s: %v", w.Title, err)
				}
				fmt.Println("updated work", existing.Id, w.Title)
			}
		}
	}

	if !*onlyWork {
		for _, n := range data.Notices {
			created := parseTime(n.Created)
			if created == nil {
				created = &now
			}
			content := rewriteContent(n.Content)
			cover := upload("notice/legacy/", n.Cover)
			brief := strings.TrimSpace(n.Summary)
			if brief == "" {
				brief = lib.MakeBrief(content, 200)
			}
			var existing models.Article
			models.ConnInstance.Where("title = ? AND articleType = ?", n.Title, models.ArticleTypeNotice).First(&existing)
			if existing.Id == 0 {
				row := models.Article{
					Title:        n.Title,
					Content:      content,
					ContentType:  "markdown",
					PubStatus:    1,
					AuthorId:     1,
					Visibility:   models.VisibilityPublic,
					AllowComment: 0,
					ArticleType:  models.ArticleTypeNotice,
					Brief:        brief,
					Headimage:    cover,
					CreateTime:   *created,
					UpdateTime:   *created,
				}
				if err := models.ConnInstance.Create(&row).Error; err != nil {
					log.Fatalf("create notice %s: %v", n.Title, err)
				}
				if err := models.ConnInstance.Model(&row).Update("allowComment", 0).Error; err != nil {
					log.Fatalf("close comments %s: %v", n.Title, err)
				}
				fmt.Println("created notice", row.Id, n.Title)
			} else {
				updates := map[string]interface{}{
					"content":      content,
					"contentType":  "markdown",
					"pubStatus":    1,
					"visibility":   models.VisibilityPublic,
					"allowComment": 0,
					"articleType":  models.ArticleTypeNotice,
					"brief":        brief,
					"headimage":    cover,
					"createTime":   *created,
					"updateTime":   time.Now(),
				}
				if err := models.ConnInstance.Model(&models.Article{}).Where("id = ?", existing.Id).Updates(updates).Error; err != nil {
					log.Fatalf("update notice %s: %v", n.Title, err)
				}
				fmt.Println("updated notice", existing.Id, n.Title)
			}
		}
	}
	fmt.Println("done")
}
