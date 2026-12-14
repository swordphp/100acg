// Command import2020 一次性导入 2020 四驱车赛道设计比赛(历史活动,
// 作品作者不是站点账号,用 AuthorName 展示)。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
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
	Created   string `json:"created"`
	BaseVotes int    `json:"baseVotes"`
}

type voteSeed struct {
	Author    string `json:"author"`
	Title     string `json:"title"`
	BaseVotes int    `json:"baseVotes"`
}

const activityTitle = "2020四驱车赛道设计比赛"

func main() {
	worksPath := flag.String("works", "works.json", "works metadata json")
	votesPath := flag.String("votes", "", "update baseVotes from json (author/title/baseVotes)")
	contentOnly := flag.Bool("content-only", false, "only refresh the activity markdown content")
	uploadDir := flag.String("upload-dir", "", "upload this dir's webp files to qiniu and point covers at the CDN")
	coverBase := flag.String("cover-base", "https://cdn.100acg.cc/activity/2020-track/", "cover url prefix for imported works")
	cover := flag.String("cover", "", "activity cover url (default cover-base + cover.webp)")
	flag.Parse()
	if *cover == "" {
		*cover = *coverBase + "cover.webp"
	}

	conf, err := lib.LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := models.Connect(conf); err != nil {
		log.Fatalf("connect db: %v", err)
	}

	var activity models.Activity
	models.ConnInstance.Where("title = ?", activityTitle).First(&activity)
	if activity.Id == 0 {
		log.Fatalf("activity %q not found", activityTitle)
	}

	// 把本地 webp 传到七牛,并把活动/作品封面改成 CDN 地址。
	if *uploadDir != "" {
		localConf := make(map[string]string, len(conf))
		for k, v := range conf {
			localConf[k] = v
		}
		// 迁移图片的 key 直接用 activity/2020-track/<file>,不加用户配置的前缀。
		localConf["qiniuoss.pathto"] = ""
		lib.ConfigureStorage(localConf)
		if !lib.QiNiuUploader.Configured() {
			log.Fatalf("qiniu is not configured")
		}
		base := localConf["fileviewurlpre"]
		if base == "" {
			log.Fatalf("fileviewurlpre is empty, cannot build CDN urls")
		}
		if !strings.HasSuffix(base, "/") {
			base += "/"
		}

		uploadOne := func(name string) string {
			data, err := os.ReadFile(filepath.Join(*uploadDir, name))
			if err != nil {
				log.Fatalf("read %s: %v", name, err)
			}
			key, err := lib.QiNiuUploader.UpLoadFile("activity/2020-track/"+name, data, int64(len(data)))
			if err != nil {
				log.Fatalf("upload %s: %v", name, err)
			}
			return base + key
		}

		coverURL := uploadOne("cover.webp")
		if err := models.ConnInstance.Model(&models.Activity{}).
			Where("id = ?", activity.Id).
			Update("cover", coverURL).Error; err != nil {
			log.Fatalf("update activity cover: %v", err)
		}

		var works []models.ActivityWork
		if err := models.ConnInstance.Where("activityId = ? AND userId < 0", activity.Id).Find(&works).Error; err != nil {
			log.Fatalf("list works: %v", err)
		}
		for _, w := range works {
			name := filepath.Base(w.Cover)
			url := uploadOne(name)
			if err := models.ConnInstance.Model(&models.ActivityWork{}).
				Where("id = ?", w.Id).
				Update("cover", url).Error; err != nil {
				log.Fatalf("update work cover %d: %v", w.Id, err)
			}
		}
		fmt.Printf("uploaded cover + %d work images to %s\n", len(works), base)
		return
	}

	// 只刷新活动正文,不动作品。
	if *contentOnly {
		if err := models.ConnInstance.Model(&models.Activity{}).
			Where("id = ?", activity.Id).
			Update("content", activityContent).Error; err != nil {
			log.Fatalf("update content: %v", err)
		}
		fmt.Println("updated activity content", activity.Id)
		return
	}

	// 只更新历史票数,不动作品与 id。
	if *votesPath != "" {
		raw, err := os.ReadFile(*votesPath)
		if err != nil {
			log.Fatalf("read votes: %v", err)
		}
		var votes []voteSeed
		if err := json.Unmarshal(raw, &votes); err != nil {
			log.Fatalf("parse votes: %v", err)
		}
		for _, v := range votes {
			res := models.ConnInstance.Model(&models.ActivityWork{}).
				Where("activityId = ? AND authorName = ? AND title = ?", activity.Id, v.Author, v.Title).
				Update("baseVotes", v.BaseVotes)
			if res.Error != nil {
				log.Fatalf("update %s/%s: %v", v.Author, v.Title, res.Error)
			}
			if res.RowsAffected == 0 {
				fmt.Printf("WARN no work matched %s / %s\n", v.Author, v.Title)
			}
		}
		fmt.Printf("updated %d works' baseVotes\n", len(votes))
		return
	}

	raw, err := os.ReadFile(*worksPath)
	if err != nil {
		log.Fatalf("read works: %v", err)
	}
	var seeds []workSeed
	if err := json.Unmarshal(raw, &seeds); err != nil {
		log.Fatalf("parse works: %v", err)
	}

	cst := time.FixedZone("CST", 8*3600)
	start := time.Date(2020, 9, 16, 0, 0, 0, 0, cst)
	signupEnd := time.Date(2020, 9, 30, 23, 59, 0, 0, cst)
	submitEnd := time.Date(2020, 10, 31, 23, 59, 0, 0, cst)
	voteEnd := time.Date(2020, 11, 6, 23, 59, 0, 0, cst)

	var existing models.Activity
	models.ConnInstance.Where("title = ?", activityTitle).First(&existing)
	activityID := existing.Id
	if activityID == 0 {
		activityID, err = new(models.Activity).CreateActivity(models.Activity{
			Title:       activityTitle,
			Cover:       *cover,
			Summary:     "第三届动漫社四驱车比赛的赛道设计征集。37 件投稿,从百度科技园、bilibili 到中国结,把四驱车赛道画成了一个个脑洞。",
			Content:     activityContent,
			Location:    "线上",
			Mode:        models.ActivityModeWork,
			StartTime:   start,
			EndTime:     &voteEnd,
			SignupStart: &start,
			SignupEnd:   &signupEnd,
			SubmitEnd:   &submitEnd,
			VoteEnd:     &voteEnd,
		})
		if err != nil {
			log.Fatalf("create activity: %v", err)
		}
		fmt.Println("created activity", activityID)
	} else {
		upd := existing
		upd.Cover = *cover
		upd.Summary = "第三届动漫社四驱车比赛的赛道设计征集。37 件投稿,从百度科技园、bilibili 到中国结,把四驱车赛道画成了一个个脑洞。"
		upd.Content = activityContent
		upd.Location = "线上"
		upd.Mode = models.ActivityModeWork
		upd.StartTime = start
		upd.EndTime = &voteEnd
		upd.SignupStart = &start
		upd.SignupEnd = &signupEnd
		upd.SubmitEnd = &submitEnd
		upd.VoteEnd = &voteEnd
		if err := new(models.Activity).UpdateActivity(upd); err != nil {
			log.Fatalf("update activity: %v", err)
		}
		fmt.Println("updating activity", activityID)
		// 重新导入前清掉旧的迁移作品(负 userId 只代表历史作品)
		models.ConnInstance.Where("activityId = ? AND userId < 0", activityID).Delete(&models.ActivityWork{})
	}

	now := time.Now()
	for i, s := range seeds {
		created, parseErr := time.ParseInLocation("2006-01-02 15:04:05", s.Created, cst)
		if parseErr != nil {
			created = now
		}
		row := models.ActivityWork{
			ActivityId: activityID,
			UserId:     -(i + 1),
			AuthorName: s.Author,
			BaseVotes:  s.BaseVotes,
			Title:      s.Title,
			Cover:      *coverBase + s.File,
			Content:    s.Content,
			CreateTime: created,
			UpdateTime: created,
		}
		if err := models.ConnInstance.Create(&row).Error; err != nil {
			log.Fatalf("create work %q: %v", s.Title, err)
		}
	}
	fmt.Printf("imported %d works into activity %d\n", len(seeds), activityID)
}

const activityContent = `# 2020 四驱车赛道设计比赛

我们预计在年底举办第三届动漫社四驱车比赛,现向大家征集赛道设计。

## 设计要求

- 赛道宽度为 115mm,壁高度为 50mm
- 单向三车道单循环,总长度不少于 10m,不多于 150m
- 单节长度 500mm,转弯半径 500mm(单节弯 45 度)
- 立交桥不多于 3 个,占 2 节直道长度
- 可以设置波浪道、马鞍道、斜道等
- 考虑到难度,不设跳台和大回环

投稿形式为图片、手绘均可,每人不设投稿上限。本次活动投稿截止日期为 10 月 31 日,没有奖品。

赛道设计工具:[96楼四驱车赛道设计器](http://www.96lou.com/4wd/)

> 本页内容与作品图片整理自 100°C 动漫社知识库。作品按当年的投票区顺序收录,票数为知识库页面的点赞数。
`
