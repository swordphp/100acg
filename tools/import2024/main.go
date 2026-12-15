// Command import2024 导入 2024 年历史活动与作品。
// 数据来自知识库「2024活动」节点;作品作者不是站点账号,用 authorName 展示。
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
	Author    string `json:"author"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	File      string `json:"file"`
	BaseVotes int    `json:"baseVotes"`
	Created   string `json:"created"`
}

type activitySeed struct {
	Key         string     `json:"key"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Content     string     `json:"content"`
	Location    string     `json:"location"`
	Mode        string     `json:"mode"`
	Status      string     `json:"status"`
	StartTime   string     `json:"startTime"`
	EndTime     string     `json:"endTime"`
	SignupStart string     `json:"signupStart"`
	SignupEnd   string     `json:"signupEnd"`
	SubmitEnd   string     `json:"submitEnd"`
	VoteEnd     string     `json:"voteEnd"`
	Cover       string     `json:"cover"`
	Works       []workSeed `json:"works"`
}

type dataFile struct {
	Activities []activitySeed `json:"activities"`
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
	dataPath := flag.String("data", "activities.json", "activities json")
	uploadDir := flag.String("upload-dir", "", "flat dir with webp files referenced by the json")
	onlyKey := flag.String("only", "", "only import this activity key")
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

	upload := func(name string) string {
		if name == "" {
			return ""
		}
		if u, ok := urls[name]; ok {
			return u
		}
		if *uploadDir == "" {
			log.Fatalf("work image %q needs -upload-dir", name)
		}
		bin, err := os.ReadFile(filepath.Join(*uploadDir, name))
		if err != nil {
			log.Fatalf("read %s: %v", name, err)
		}
		key, err := lib.QiNiuUploader.UpLoadFile("activity/2024/"+name, bin, int64(len(bin)))
		if err != nil {
			log.Fatalf("upload %s: %v", name, err)
		}
		urls[name] = cdnBase + key
		fmt.Println("uploaded", name, "->", urls[name])
		return urls[name]
	}

	// 正文里的本地图片(webp 文件名)先上传七牛,再替换为 CDN 地址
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
			return "![" + sub[1] + "](" + upload(src) + ")"
		})
	}

	loc := time.FixedZone("CST", cstOffset)
	now := time.Now()
	for _, a := range data.Activities {
		if *onlyKey != "" && a.Key != *onlyKey {
			continue
		}
		start := parseTime(a.StartTime)
		if start == nil {
			log.Fatalf("activity %s has no startTime", a.Title)
		}
		mode := strings.TrimSpace(a.Mode)
		if mode == "" {
			mode = models.ActivityModeWork
		}
		status := strings.TrimSpace(a.Status)
		if status == "" {
			status = models.ActivityStatusNormal
		}

		row := models.Activity{
			Title:       a.Title,
			Cover:       upload(a.Cover),
			Summary:     a.Summary,
			Content:     rewriteContent(a.Content),
			Location:    a.Location,
			Mode:        mode,
			Status:      status,
			StartTime:   *start,
			EndTime:     parseTime(a.EndTime),
			SignupStart: parseTime(a.SignupStart),
			SignupEnd:   parseTime(a.SignupEnd),
			SubmitEnd:   parseTime(a.SubmitEnd),
			VoteEnd:     parseTime(a.VoteEnd),
		}

		var existing models.Activity
		models.ConnInstance.Where("title = ?", a.Title).First(&existing)
		activityID := existing.Id
		if activityID == 0 {
			activityID, err = new(models.Activity).CreateActivity(row)
			if err != nil {
				log.Fatalf("create %s: %v", a.Title, err)
			}
			fmt.Println("created activity", activityID, a.Title)
		} else {
			row.Id = activityID
			if err := new(models.Activity).UpdateActivity(row); err != nil {
				log.Fatalf("update %s: %v", a.Title, err)
			}
			if err := models.ConnInstance.Where("activityId = ? AND userId < 0", activityID).Delete(&models.ActivityWork{}).Error; err != nil {
				log.Fatalf("clear works %s: %v", a.Title, err)
			}
			fmt.Println("updated activity", activityID, a.Title)
		}

		for i, w := range a.Works {
			created := parseTime(w.Created)
			if created == nil {
				created = &now
			}
			work := models.ActivityWork{
				ActivityId: activityID,
				UserId:     -(i + 1),
				AuthorName: w.Author,
				BaseVotes:  w.BaseVotes,
				Title:      w.Title,
				Cover:      upload(w.File),
				Content:    rewriteContent(w.Content),
				CreateTime: *created,
				UpdateTime: *created,
			}
			if err := models.ConnInstance.Create(&work).Error; err != nil {
				log.Fatalf("create work %s/%s: %v", a.Title, w.Title, err)
			}
		}
		fmt.Printf("  %d works\n", len(a.Works))
	}
	_ = loc
	fmt.Println("done")
}
