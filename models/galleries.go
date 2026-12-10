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
}

func (GalleryImage) TableName() string {
	return "happyblog_tblGalleryImage"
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
	err = q.Order("updateTime DESC, id DESC").Find(&rows).Error
	if err != nil {
		Logf("get galleries err", "%v", err)
	}
	return
}

// GetGalleryForViewer 返回读者可见的单个图集。
func (Gallery) GetGalleryForViewer(viewer ArticleViewer, id int) (row Gallery, err error) {
	err = viewerGalleryQuery(viewer).Where("id = ?", id).First(&row).Error
	return
}

// GetGalleriesByArticleForViewer 返回某篇文章下读者可见的图集。
func (Gallery) GetGalleriesByArticleForViewer(viewer ArticleViewer, articleId int) (rows []Gallery, err error) {
	err = viewerGalleryQuery(viewer).
		Where("articleId = ?", articleId).
		Order("id ASC").Find(&rows).Error
	return
}

// GetAllGalleries 后台图集列表(包含全部图片与可见范围)。
func (Gallery) GetAllGalleries() (rows []Gallery, err error) {
	err = ConnInstance.Preload("Images", preloadImages).
		Order("updateTime DESC, id DESC").Find(&rows).Error
	if err != nil {
		Logf("get all galleries err", "%v", err)
	}
	return
}

// GetGalleriesByAuthor 返回某成员自己的全部相册(含关联文章的相册),供成员中心管理。
func (Gallery) GetGalleriesByAuthor(authorId int) (rows []Gallery, err error) {
	err = ConnInstance.Preload("Images", preloadImages).
		Where("authorId = ?", authorId).
		Order("updateTime DESC, id DESC").Find(&rows).Error
	if err != nil {
		Logf("get galleries by author err", "%v", err)
	}
	return
}

// GetGalleryByArticleId 返回某篇文章关联的图集(供文章编辑回显,不做过可见性过滤)。
func (Gallery) GetGalleryByArticleId(articleId int) (row Gallery, err error) {
	err = ConnInstance.Preload("Images", preloadImages).
		Where("articleId = ?", articleId).
		Order("id DESC").First(&row).Error
	return
}

// GetGalleryInfo 按 ID 返回图集(后台编辑使用,不做过可见性过滤)。
func (Gallery) GetGalleryInfo(id int) (row Gallery, err error) {
	err = ConnInstance.Preload("Images", preloadImages).First(&row, id).Error
	return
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

// RemoveGallery 删除图集及其图片。
func (model Gallery) RemoveGallery(id int) {
	if err := ConnInstance.Where("galleryId = ?", id).Delete(&GalleryImage{}).Error; err != nil {
		Logf("remove gallery images err", "%v", err)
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
