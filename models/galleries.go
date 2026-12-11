package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
	. "happyblog/library"
)

// Gallery 图集:一组图片,可独立存在,也可挂在某篇文章下(ArticleId > 0)。
// 可见范围与文章一致:public | member(默认) | private。
type Gallery struct {
	Id          int            `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"column:title;size:120" json:"title"`
	Description string         `gorm:"column:description;size:500" json:"description"`
	ArticleId   int            `gorm:"column:articleId;index" json:"articleId"`
	AuthorId    int            `gorm:"column:authorId" json:"-"`
	Visibility  string         `gorm:"column:visibility;size:16;default:member" json:"visibility"`
	CreateTime  time.Time      `gorm:"column:createTime" json:"createTime"`
	UpdateTime  time.Time      `gorm:"column:updateTime" json:"updateTime"`
	Images      []GalleryImage `gorm:"foreignKey:GalleryId" json:"images"`
	Tags        []Tags         `gorm:"-" json:"tags"`
}

func (Gallery) TableName() string {
	return "happyblog_tblGallery"
}

// GalleryImage 图集中的单张图片。
type GalleryImage struct {
	Id        int    `gorm:"primaryKey" json:"id"`
	GalleryId int    `gorm:"column:galleryId;index" json:"-"`
	Url       string `gorm:"column:url;size:512" json:"url"`
	Sort      int    `gorm:"column:sort" json:"sort"`
	// ThumbUrl 是七牛 CDN 图片的 480px 缩略图地址;外链为空,前端回退到 Url.
	ThumbUrl string `gorm:"-" json:"thumbUrl,omitempty"`
}

func (GalleryImage) TableName() string {
	return "happyblog_tblGalleryImage"
}

// GalleryTag 相册与标签的关联表。
type GalleryTag struct {
	GalleryId int `gorm:"column:galleryId;primaryKey" json:"galleryId"`
	TagId     int `gorm:"column:tagId;primaryKey" json:"tagId"`
}

func (GalleryTag) TableName() string {
	return "happyblog_tblGalleryTag"
}

// loadGalleryTags 批量为相册补充标签(相册列表/详情共用,避免 N+1 查询)。
func loadGalleryTags(rows []Gallery) {
	if len(rows) == 0 {
		return
	}
	for i := range rows {
		rows[i].Tags = []Tags{}
	}
	ids := make([]int, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.Id)
	}
	var links []GalleryTag
	if err := ConnInstance.Where("galleryId in ?", ids).Find(&links).Error; err != nil {
		Logf("get gallery tags err", "%v", err)
		return
	}
	if len(links) == 0 {
		return
	}
	tagIds := make([]int, 0, len(links))
	for _, l := range links {
		tagIds = append(tagIds, l.TagId)
	}
	var tags []Tags
	if err := ConnInstance.Where("id in ?", tagIds).Order("id ASC").Find(&tags).Error; err != nil {
		Logf("get gallery tag names err", "%v", err)
		return
	}
	tagById := make(map[int]Tags, len(tags))
	for _, t := range tags {
		tagById[t.Id] = t
	}
	pos := make(map[int]int, len(rows))
	for i, r := range rows {
		pos[r.Id] = i
	}
	for _, l := range links {
		t, ok := tagById[l.TagId]
		if !ok {
			continue
		}
		i, ok := pos[l.GalleryId]
		if !ok {
			continue
		}
		rows[i].Tags = append(rows[i].Tags, t)
	}
}

// fillGalleryThumbs 为相册图片补上七牛缩略图地址;外链没有图片处理能力,保持为空.
func fillGalleryThumbs(rows []Gallery) {
	for i := range rows {
		for j := range rows[i].Images {
			rows[i].Images[j].ThumbUrl = ThumbURL(rows[i].Images[j].Url, 480)
		}
	}
}

// findGalleries 执行查询并补充相册标签、缩略图地址。
func findGalleries(q *gorm.DB) (rows []Gallery, err error) {
	err = q.Find(&rows).Error
	if err == nil {
		loadGalleryTags(rows)
		fillGalleryThumbs(rows)
	}
	return
}

// findGallery 查询单个相册并补充标签、缩略图地址。
func findGallery(q *gorm.DB) (row Gallery, err error) {
	if err = q.First(&row).Error; err != nil {
		return
	}
	rows := []Gallery{row}
	loadGalleryTags(rows)
	fillGalleryThumbs(rows)
	return rows[0], nil
}

// ReplaceTags 用新的标签集合整体替换相册标签(只保留真实存在的标签)。
func (model Gallery) ReplaceTags(galleryId int, tagIds []int) error {
	return ConnInstance.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("galleryId = ?", galleryId).Delete(&GalleryTag{}).Error; err != nil {
			return err
		}
		if len(tagIds) == 0 {
			return nil
		}
		var exist []int
		if err := tx.Model(&Tags{}).Where("id in ?", tagIds).Pluck("id", &exist).Error; err != nil {
			return err
		}
		seen := make(map[int]bool, len(exist))
		for _, tid := range exist {
			if tid <= 0 || seen[tid] {
				continue
			}
			seen[tid] = true
			if err := tx.Create(&GalleryTag{GalleryId: galleryId, TagId: tid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// preloadImages 统一按 sort、id 顺序加载图集图片
func preloadImages(db *gorm.DB) *gorm.DB {
	return db.Order("sort ASC, id ASC")
}

// viewerGalleryQuery 构造读者可见的图集查询:
//   - 可见范围按读者身份过滤(与文章相同的矩阵);
//   - 关联文章的图集只在该文章已发布时出现。
func viewerGalleryQuery(viewer ArticleViewer) *gorm.DB {
	q := ConnInstance.Model(&Gallery{}).
		Preload("Images", preloadImages).
		Where("(articleId = 0 OR articleId IN (SELECT id FROM happyblog_tblArticle WHERE pubStatus = 1))")
	if cond, args := viewer.visibilityCond(); cond != "" {
		q = q.Where(cond, args...)
	}
	return q
}

// GetGalleriesForViewer 返回读者可见的图集列表,limit<=0 表示不限条数。
func (Gallery) GetGalleriesForViewer(viewer ArticleViewer, limit int) (rows []Gallery, err error) {
	q := viewerGalleryQuery(viewer)
	if limit > 0 {
		q = q.Limit(limit)
	}
	rows, err = findGalleries(q.Order("updateTime DESC, id DESC"))
	if err != nil {
		Logf("get galleries err", "%v", err)
	}
	return
}

// GetGalleryForViewer 返回读者可见的单个图集。
func (Gallery) GetGalleryForViewer(viewer ArticleViewer, id int) (row Gallery, err error) {
	return findGallery(viewerGalleryQuery(viewer).Where("id = ?", id))
}

// GetGalleriesByArticleForViewer 返回某篇文章下读者可见的图集。
func (Gallery) GetGalleriesByArticleForViewer(viewer ArticleViewer, articleId int) (rows []Gallery, err error) {
	return findGalleries(viewerGalleryQuery(viewer).
		Where("articleId = ?", articleId).
		Order("id ASC"))
}

// GetAllGalleries 后台图集列表(包含全部图片与可见范围)。
func (Gallery) GetAllGalleries() (rows []Gallery, err error) {
	rows, err = findGalleries(ConnInstance.Preload("Images", preloadImages).
		Order("updateTime DESC, id DESC"))
	if err != nil {
		Logf("get all galleries err", "%v", err)
	}
	return
}

// GetGalleriesByAuthor 返回某成员自己的全部相册(含关联文章的相册),供成员中心管理。
func (Gallery) GetGalleriesByAuthor(authorId int) (rows []Gallery, err error) {
	rows, err = findGalleries(ConnInstance.Preload("Images", preloadImages).
		Where("authorId = ?", authorId).
		Order("updateTime DESC, id DESC"))
	if err != nil {
		Logf("get galleries by author err", "%v", err)
	}
	return
}

// GetGalleryByArticleId 返回某篇文章关联的图集(供文章编辑回显,不做过可见性过滤)。
func (Gallery) GetGalleryByArticleId(articleId int) (row Gallery, err error) {
	return findGallery(ConnInstance.Preload("Images", preloadImages).
		Where("articleId = ?", articleId).
		Order("id DESC"))
}

// GetGalleryInfo 按 ID 返回图集(后台编辑使用,不做过可见性过滤)。
func (Gallery) GetGalleryInfo(id int) (row Gallery, err error) {
	return findGallery(ConnInstance.Preload("Images", preloadImages).Where("id = ?", id))
}

// SaveGallery 新建或更新图集,并整体替换图片列表。
func (model Gallery) SaveGallery(row Gallery, urls []string) (id int, err error) {
	now := time.Now()
	row.Visibility = NormalizeVisibility(row.Visibility)
	if row.Id == 0 {
		row.CreateTime = now
		row.UpdateTime = now
		if err = ConnInstance.Create(&row).Error; err != nil {
			Logf("create gallery err", "%v", err)
			return 0, err
		}
		id = row.Id
	} else {
		id = row.Id
		if err = ConnInstance.Model(&model).Where("id = ?", id).Updates(map[string]interface{}{
			"title":       row.Title,
			"description": row.Description,
			"articleId":   row.ArticleId,
			"visibility":  row.Visibility,
			"updateTime":  now,
		}).Error; err != nil {
			Logf("update gallery err", "%v", err)
			return 0, err
		}
	}
	if err = model.ReplaceImages(id, urls); err != nil {
		Logf("replace gallery images err", "%v", err)
	}
	return id, err
}

// ReplaceImages 用新的 URL 列表整体替换图集图片。
func (model Gallery) ReplaceImages(galleryId int, urls []string) error {
	return ConnInstance.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("galleryId = ?", galleryId).Delete(&GalleryImage{}).Error; err != nil {
			return err
		}
		sort := 0
		for _, u := range urls {
			u = strings.TrimSpace(u)
			if u == "" {
				continue
			}
			if err := tx.Create(&GalleryImage{GalleryId: galleryId, Url: u, Sort: sort}).Error; err != nil {
				return err
			}
			sort++
		}
		return nil
	})
}

// RemoveGallery 删除图集及其图片与标签关联。
func (model Gallery) RemoveGallery(id int) {
	if err := ConnInstance.Where("galleryId = ?", id).Delete(&GalleryImage{}).Error; err != nil {
		Logf("remove gallery images err", "%v", err)
	}
	if err := ConnInstance.Where("galleryId = ?", id).Delete(&GalleryTag{}).Error; err != nil {
		Logf("remove gallery tags err", "%v", err)
	}
	if err := ConnInstance.Delete(&Gallery{}, id).Error; err != nil {
		Logf("remove gallery err", "%v", err)
	}
}

// DeleteByArticle 删除某篇文章关联的全部图集(文章被删除时调用)。
func (model Gallery) DeleteByArticle(articleId int) {
	var ids []int
	if err := ConnInstance.Model(&Gallery{}).Where("articleId = ?", articleId).Pluck("id", &ids).Error; err != nil {
		Logf("list article galleries err", "%v", err)
		return
	}
	for _, id := range ids {
		model.RemoveGallery(id)
	}
}

// SyncArticleVisibility 让文章关联的图集跟随文章可见范围变化。
func (model Gallery) SyncArticleVisibility(articleId int, visibility string) {
	err := ConnInstance.Model(&model).Where("articleId = ?", articleId).Updates(map[string]interface{}{
		"visibility": NormalizeVisibility(visibility),
		"updateTime": time.Now(),
	}).Error
	if err != nil {
		Logf("sync gallery visibility err", "%v", err)
	}
}
