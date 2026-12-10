package models

import (
	. "happyblog/library"
	"strings"
	"time"
)

// 文章可见范围:public(所有人) | member(仅社团成员,默认) | private(仅作者与管理员)
const (
	VisibilityPublic  = "public"
	VisibilityMember  = "member"
	VisibilityPrivate = "private"
)

// NormalizeVisibility 归一化可见范围,未知值一律按「仅社团成员」处理
func NormalizeVisibility(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case VisibilityPublic:
		return VisibilityPublic
	case VisibilityPrivate:
		return VisibilityPrivate
	default:
		return VisibilityMember
	}
}

// ArticleViewer 描述当前读者身份,用于文章可见范围过滤
type ArticleViewer struct {
	LoggedIn bool
	UserId   int
	IsAdmin  bool
}

// visibilityCond 返回当前读者可见文章对应的 WHERE 条件(条件自带括号,便于与其它条件 AND 组合)
func (viewer ArticleViewer) visibilityCond() (string, []interface{}) {
	if viewer.IsAdmin {
		return "", nil
	}
	// 兼容旧数据:visibility 为空/NULL 时按 member 处理
	col := "IFNULL(NULLIF(visibility,''),'member')"
	if viewer.LoggedIn {
		return "(" + col + " IN (?, ?) OR (" + col + " = ? AND authorId = ?))",
			[]interface{}{VisibilityPublic, VisibilityMember, VisibilityPrivate, viewer.UserId}
	}
	return col + " = ?", []interface{}{VisibilityPublic}
}

type Article struct {
	Id           int       `gorm:"primaryKey" json:"id"`
	Title        string    `gorm:"column:title" json:"title"`
	Content      string    `gorm:"column:content" json:"content,omitempty"`
	ContentType  string    `gorm:"column:contentType;size:16" json:"contentType"` // markdown(默认/空) | html(富文本)
	PubStatus    int8      `gorm:"column:pubStatus" json:"pubStatus,omitempty"`
	CreateTime   time.Time `gorm:"column:createTime"   json:"createTime"`
	UpdateTime   time.Time `gorm:"column:updateTime"  json:"updateTime"`
	AuthorInfo   User      `gorm:"foreignKey:AuthorId;references:Id" json:"authorInfo"`
	AuthorId     int       `gorm:"column:authorId" json:"-"`
	IndependPage int8      `gorm:"column:independPage" json:"independPage"`
	AllowComment int8      `gorm:"column:allowComment;default:1" json:"allowComment"` // 1=允许评论 0=关闭
	Brief        string    `gorm:"column:brief" json:"brief"`
	Keywords     string    `gorm:"column:keywords" json:"keywords"`
	Headimage    string    `gorm:"column:headimage" json:"headimage"`
	Uri          string    `gorm:"column:uri" json:"uri,omitempty"`
	// 可见范围:public | member(默认) | private
	Visibility string `gorm:"column:visibility;size:16;default:member" json:"visibility"`
}

func (Article) TableName() string {
	return "happyblog_tblArticle"
}

/**
 * 通过文章ID 获取文章的内容
 *
 * param: int id
 * return: ArticleRow
 * return: error
 */
func (Article) GetArticleInfo(id int) (row Article, err error) {
	err = ConnInstance.Preload("AuthorInfo").First(&row, id).Error
	return
}

/**
 * 通过文章ID 获取已发布文章的内容(供公开API/读者端使用)
 * 仅返回 pubStatus=1 且对当前读者可见的文章,草稿与无权访问的内容不可见
 *
 * param: ArticleViewer viewer 读者身份
 * param: int id
 * return: Article
 * return: error
 */
func (Article) GetPublishedArticleInfo(viewer ArticleViewer, id int) (row Article, err error) {
	q := ConnInstance.Preload("AuthorInfo").
		Where("id = ? and pubStatus = ?", id, 1)
	if cond, args := viewer.visibilityCond(); cond != "" {
		q = q.Where(cond, args...)
	}
	err = q.First(&row).Error
	return
}

/**
 * 兼容旧库:早期文章没有 visibility 字段,统一迁移为「仅社团成员可见」
 */
func (model Article) MigrateVisibility() {
	err := ConnInstance.Model(&model).
		Where("visibility IS NULL OR visibility = '' OR visibility NOT IN (?)",
			[]string{VisibilityPublic, VisibilityMember, VisibilityPrivate}).
		Update("visibility", VisibilityMember).Error
	if err != nil {
		Logf("migrate article visibility err", "%v", err)
	}
}

/**
 * 返回总数据行数
 *
 * return: int
 * return: error
 */
func (model Article) GetArticlesTotal() (total int, err error) {
	var cnt int64
	err = ConnInstance.Model(&model).Count(&cnt).Error
	total = int(cnt)
	return
}

/**
 * 返回已发布(非独立页)文章的总数,供读者端分页使用
 *
 * param: ArticleViewer viewer 读者身份
 * return: int
 * return: error
 */
func (model Article) GetPublishedTotal(viewer ArticleViewer) (total int, err error) {
	var cnt int64
	q := ConnInstance.Model(&model).
		Where("pubStatus = ? and independPage <> ?", 1, 1)
	if cond, args := viewer.visibilityCond(); cond != "" {
		q = q.Where(cond, args...)
	}
	err = q.Count(&cnt).Error
	total = int(cnt)
	return
}

/**
 * 获取用于展示的文章列表
 *
 * param: ArticleViewer viewer 读者身份
 * param: int page
 * return: []Article
 * return: error
 */
func (Article) GetArticleListView(viewer ArticleViewer, page int) (rows []Article, err error) {
	limitStart := 0
	perPage := 10
	if page <= 1 {
		limitStart = 0
	} else {
		limitStart = (page - 1) * perPage
	}
	q := ConnInstance.Select("id,title,createTime,updateTime,authorId,brief,keywords,headimage,uri,visibility").
		Preload("AuthorInfo").
		Where("pubStatus = ? and independPage <> ?", 1, 1)
	if cond, args := viewer.visibilityCond(); cond != "" {
		q = q.Where(cond, args...)
	}
	err = q.Order("updateTime DESC").
		Offset(limitStart).Limit(perPage).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, err
}

/**
 * 获取首页混合流用的已发布文章(按更新时间倒序,最多 limit 条)
 *
 * param: ArticleViewer viewer 读者身份
 * param: int limit
 * return: []Article
 * return: error
 */
func (Article) GetPublishedArticlesForFeed(viewer ArticleViewer, limit int) (rows []Article, err error) {
	if limit <= 0 {
		return
	}
	q := ConnInstance.Select("id,title,createTime,updateTime,authorId,brief,keywords,headimage,uri,visibility").
		Preload("AuthorInfo").
		Where("pubStatus = ? and independPage <> ?", 1, 1)
	if cond, args := viewer.visibilityCond(); cond != "" {
		q = q.Where(cond, args...)
	}
	err = q.Order("updateTime DESC, id DESC").Limit(limit).Find(&rows).Error
	if err != nil {
		Logf("get feed articles err", "%v", err)
	}
	return
}

/**
 * 通过一组文章ID获取已发布且对当前读者可见的文章(供标签页/专辑页使用),按更新时间倒序
 *
 * param: ArticleViewer viewer 读者身份
 * param: []int ids
 * return: []Article
 * return: error
 */
func (Article) GetPublishedArticlesByIds(viewer ArticleViewer, ids []int) (rows []Article, err error) {
	if len(ids) == 0 {
		return
	}
	q := ConnInstance.Select("id,title,createTime,updateTime,authorId,brief,keywords,headimage,uri,visibility").
		Preload("AuthorInfo").
		Where("id in (?) and pubStatus = ?", ids, 1)
	if cond, args := viewer.visibilityCond(); cond != "" {
		q = q.Where(cond, args...)
	}
	err = q.Order("updateTime DESC").
		Find(&rows).Error
	if err != nil {
		Logf("get published articles by ids err", "%v", err)
	}
	return
}

/**
 * 通过排序字段获取
 *
 * param: string order
 * param: int    page
 * return: []ArticleRow
 * return: error
 */
func (Article) GetArticlesList(order string, page int) (rows []Article, err error) {
	allowOrder := map[string]int8{
		"createTime ASC":  1,
		"createTime DESC": 1,
		"updateTime DESC": 1,
		"updateTime ASC":  1,
		"pubStatus ASC":   1,
		"pubStatus DESC":  1,
	}
	if allowOrder[order] != 1 {
		Logf("order string not allow", "%v", order)
		return
	}

	limitStart := 0
	perPage := 20
	if page <= 1 {
		limitStart = 0
	} else {
		limitStart = (page - 1) * perPage
	}
	ConnInstance.Preload("AuthorInfo").Order(order).Offset(limitStart).Limit(perPage).Find(&rows)
	return rows, err
}

/**
 * 创建一个文章，返回创建的ID
 *
 * param: ArticleRow row
 * return: int
 */
func (model Article) CreateArticleRow(row Article) (insertId int) {
	row.CreateTime = time.Now()
	row.UpdateTime = time.Now()
	row.Visibility = NormalizeVisibility(row.Visibility)
	// 记住调用方期望的开关值:GORM 在带 default 标签时可能把结构体字段回填成默认值
	allowComment := row.AllowComment
	err := ConnInstance.Model(&model).Create(&row).Error
	if err != nil {
		Logf("create article err", "%v", err)
	}
	// allowComment 带默认值标签时零值会被 GORM 忽略,这里显式写入一次,保证「关闭评论」能生效
	if row.Id > 0 {
		if err := ConnInstance.Model(&model).Where("id = ?", row.Id).Update("allowComment", allowComment).Error; err != nil {
			Logf("create article allowComment err", "%v", err)
		}
	}
	return row.Id
}

/**
 * 更新文章内容，返回受影响的行数
 *
 * param: ArticleRow row
 * return: int
 */
func (model Article) UpdateArticleRow(row Article) (affectRows int64) {
	row.UpdateTime = time.Now()
	db := ConnInstance.Model(&model).Updates(row)
	if db.Error != nil {
		Logf("update article err", "%v", row)
		return 0
	}
	// Updates(struct) 会跳过零值,评论开关为 0 时需要单独更新
	if err := ConnInstance.Model(&model).Where("id = ?", row.Id).Update("allowComment", row.AllowComment).Error; err != nil {
		Logf("update article allowComment err", "%v", err)
	}
	return db.RowsAffected
}

/**
 * 通过文章id删除文章
 *
 * param: int id
 * return: int64
 */
func (model Article) RemoveRow(id int) (affectRows int64) {
	db := ConnInstance.Delete(Article{}, "id = ?", id)
	if db.Error != nil {
		Logf("reomve row error", "%v", db.Error)
	}
	return db.RowsAffected
}

/**
 * 获取某个作者的全部文章(成员中心的「我的文章」),按更新时间倒序
 *
 * param: int authorId
 * return: []Article
 * return: error
 */
func (Article) GetArticlesByAuthor(authorId int) (rows []Article, err error) {
	err = ConnInstance.Preload("AuthorInfo").
		Where("authorId = ?", authorId).
		Order("updateTime DESC").
		Find(&rows).Error
	if err != nil {
		Logf("get articles by author err", "%v", err)
	}
	return
}
