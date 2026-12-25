package models

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	. "happyblog/library"
)

// 作品类型:audio(音频/翻唱) | video(视频,外链播放) | images(图片集)
const (
	WorkTypeAudio  = "audio"
	WorkTypeVideo  = "video"
	WorkTypeImages = "images"
)

// 作品审核状态:pending(待审核) | approved(已通过) | rejected(未通过)
const (
	WorkStatusPending  = "pending"
	WorkStatusApproved = "approved"
	WorkStatusRejected = "rejected"
)

// NormalizeWorkType 归一化作品类型,未知值按图片集处理
func NormalizeWorkType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case WorkTypeAudio:
		return WorkTypeAudio
	case WorkTypeVideo:
		return WorkTypeVideo
	default:
		return WorkTypeImages
	}
}

// NormalizeWorkStatus 归一化审核状态,未知值按待审核处理
func NormalizeWorkStatus(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case WorkStatusApproved:
		return WorkStatusApproved
	case WorkStatusRejected:
		return WorkStatusRejected
	default:
		return WorkStatusPending
	}
}

// Work 社员投稿作品。成员提交后进入待审核,管理员通过后才在作品专区展示。
type Work struct {
	Id          int      `gorm:"primaryKey" json:"id"`
	Title       string   `gorm:"column:title;size:200" json:"title"`
	Type        string   `gorm:"column:type;size:16;default:images;index" json:"type"`
	Description string   `gorm:"column:description;type:text" json:"description"`
	Cover       string   `gorm:"column:cover;size:512" json:"cover"`
	AudioUrl    string   `gorm:"column:audioUrl;size:512" json:"audioUrl"`
	VideoUrl    string   `gorm:"column:videoUrl;size:512" json:"videoUrl"`
	Images      []string `gorm:"column:images;serializer:json" json:"images"`
	AuthorId    int      `gorm:"column:authorId;index" json:"-"`
	// 历史作品作者没有站点账号,直接记录姓名
	AuthorName    string     `gorm:"column:authorName;size:64" json:"authorName"`
	AuthorInfo    *User      `gorm:"foreignKey:AuthorId;references:Id" json:"authorInfo,omitempty"`
	Status        string     `gorm:"column:status;size:16;default:pending;index" json:"status"`
	ReviewNote    string     `gorm:"column:reviewNote;size:500" json:"reviewNote"`
	ReviewerId    int        `gorm:"column:reviewerId" json:"-"`
	ReviewTime    *time.Time `gorm:"column:reviewTime" json:"reviewTime"`
	GuarantorId   int        `gorm:"column:guarantorId;index" json:"guarantorId"`
	GuarantorInfo *User      `gorm:"foreignKey:GuarantorId;references:Id" json:"guarantorInfo,omitempty"`
	GuaranteedAt  *time.Time `gorm:"column:guaranteedAt" json:"guaranteedAt"`
	LastRemindAt  *time.Time `gorm:"column:lastRemindAt" json:"lastRemindAt"`
	// ClaimTime 记录历史作品被社员认领的时间;为空表示尚未认领
	ClaimTime  *time.Time `gorm:"column:claimTime" json:"claimTime"`
	CreateTime time.Time  `gorm:"column:createTime" json:"createTime"`
	UpdateTime time.Time  `gorm:"column:updateTime" json:"updateTime"`
	// 以下字段由视频链接解析得到,仅用于接口返回,不落库
	VideoPlatform string `gorm:"-" json:"videoPlatform,omitempty"`
	VideoEmbed    string `gorm:"-" json:"videoEmbed,omitempty"`
	// Claimable 表示作品还没有归属账号,当前登录成员可以认领
	Claimable bool `gorm:"-" json:"claimable"`
	// CanRemind / RemindAvailableAt 用于控制「超过 12 小时可催审核」
	CanRemind         bool       `gorm:"-" json:"canRemind"`
	RemindAvailableAt *time.Time `gorm:"-" json:"remindAvailableAt,omitempty"`
	// SelfGuaranteed 表示作者本人以社员身份自审自担保
	SelfGuaranteed bool `gorm:"-" json:"selfGuaranteed"`
}

func (Work) TableName() string {
	return "happyblog_tblWork"
}

// WorkRemindCooldown 催审核的最小间隔(超过 12 小时未审核才可催审)
const WorkRemindCooldown = 12 * time.Hour

// FillDerived 补齐图片数组、视频解析与催审/担保派生状态,供接口直接返回给前端。
func (model Work) FillDerived() Work {
	if model.Images == nil {
		model.Images = []string{}
	}
	model.Claimable = model.AuthorId == 0 && model.Status == WorkStatusApproved
	model.SelfGuaranteed = model.AuthorId > 0 && model.GuarantorId == model.AuthorId
	if model.Status == WorkStatusPending {
		base := model.CreateTime
		if !model.UpdateTime.IsZero() && model.UpdateTime.After(base) {
			base = model.UpdateTime
		}
		if model.LastRemindAt != nil && model.LastRemindAt.After(base) {
			base = *model.LastRemindAt
		}
		if !base.IsZero() {
			avail := base.Add(WorkRemindCooldown)
			model.RemindAvailableAt = &avail
			model.CanRemind = !time.Now().Before(avail)
		}
	}
	if model.Type == WorkTypeVideo {
		if platform, embed, err := ParseVideoLink(model.VideoUrl); err == nil {
			model.VideoPlatform = platform
			model.VideoEmbed = embed
		}
	}
	return model
}

var (
	workBVRe = regexp.MustCompile(`(?i)(BV[0-9A-Za-z]{10})`)
	workAvRe = regexp.MustCompile(`(?i)av(\d+)`)
)

// ParseVideoLink 解析视频外链,返回平台标识与站内播放地址。
// 支持 B 站(BV/av 号)、YouTube、Vimeo 以及直链视频文件;其余站点一律拒绝。
func ParseVideoLink(raw string) (platform string, embed string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", fmt.Errorf("请填写视频链接")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", "", fmt.Errorf("视频链接必须是 http(s) 地址")
	}
	host := strings.ToLower(u.Hostname())

	switch {
	case host == "bilibili.com" || strings.HasSuffix(host, ".bilibili.com"):
		if m := workBVRe.FindStringSubmatch(u.Path + "?" + u.RawQuery); m != nil {
			return "bilibili", "https://player.bilibili.com/player.html?bvid=" + m[1] + "&page=1&high_quality=1&danmaku=0", nil
		}
		if m := workAvRe.FindStringSubmatch(u.Path + "?" + u.RawQuery); m != nil {
			return "bilibili", "https://player.bilibili.com/player.html?aid=" + m[1] + "&page=1&high_quality=1&danmaku=0", nil
		}
		return "", "", fmt.Errorf("B 站链接里没有找到 BV 号或 av 号")
	case host == "b23.tv":
		return "", "", fmt.Errorf("请复制 bilibili.com 的完整视频链接,短链 b23.tv 无法在站内播放")
	case host == "youtu.be":
		id := strings.Trim(u.Path, "/")
		if id == "" {
			return "", "", fmt.Errorf("YouTube 链接里没有找到视频 ID")
		}
		return "youtube", "https://www.youtube.com/embed/" + id, nil
	case host == "youtube.com" || strings.HasSuffix(host, ".youtube.com"):
		id := u.Query().Get("v")
		if id == "" && strings.HasPrefix(u.Path, "/shorts/") {
			id = strings.Trim(strings.TrimPrefix(u.Path, "/shorts/"), "/")
		}
		if id == "" {
			return "", "", fmt.Errorf("YouTube 链接里没有找到视频 ID")
		}
		return "youtube", "https://www.youtube.com/embed/" + id, nil
	case host == "vimeo.com" || strings.HasSuffix(host, ".vimeo.com"):
		id := strings.Trim(u.Path, "/")
		if id == "" {
			return "", "", fmt.Errorf("Vimeo 链接里没有找到视频 ID")
		}
		return "vimeo", "https://player.vimeo.com/video/" + id, nil
	}

	lowerPath := strings.ToLower(u.Path)
	for _, ext := range []string{".mp4", ".webm", ".ogg", ".ogv"} {
		if strings.HasSuffix(lowerPath, ext) {
			return "file", raw, nil
		}
	}
	return "", "", fmt.Errorf("暂不支持该视频站点,目前支持 B 站、YouTube、Vimeo 或 mp4 直链")
}

// GetWorkInfo 按 ID 获取作品(不限状态,仅供作者、担保人与管理员)。
func (Work) GetWorkInfo(id int) (row Work, err error) {
	err = ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo").First(&row, id).Error
	return row.FillDerived(), err
}

// GetApprovedWorkInfo 获取已通过审核的作品,供读者端详情使用。
func (Work) GetApprovedWorkInfo(id int) (row Work, err error) {
	err = ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo").
		Where("id = ? and status = ?", id, WorkStatusApproved).
		First(&row).Error
	return row.FillDerived(), err
}

// GetApprovedWorksPage 读者端作品列表(仅已通过审核),每页 perPage 条。
func (Work) GetApprovedWorksPage(page, perPage int) (rows []Work, err error) {
	if page < 1 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 12
	}
	err = ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo").
		Where("status = ?", WorkStatusApproved).
		Order("createTime DESC, id DESC").
		Offset((page - 1) * perPage).Limit(perPage).
		Find(&rows).Error
	if err != nil {
		Logf("get approved works err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDerived()
	}
	return
}

// GetRecentApprovedWorks 返回发布时间在 since 之后(含)的已通过作品。
// 首页作品栏只展示最近半年的作品,更早的留在作品专区。
func (Work) GetRecentApprovedWorks(since time.Time, limit int) (rows []Work, err error) {
	if limit <= 0 {
		limit = 9
	}
	err = ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo").
		Where("status = ? and createTime >= ?", WorkStatusApproved, since).
		Order("createTime DESC, id DESC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		Logf("get recent approved works err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDerived()
	}
	return
}

// GetApprovedWorksTotal 读者端已通过审核的作品总数。
func (Work) GetApprovedWorksTotal() (total int64, err error) {
	err = ConnInstance.Model(&Work{}).Where("status = ?", WorkStatusApproved).Count(&total).Error
	return
}

// GetWorksByAuthor 成员自己的作品(含待审核/未通过),按更新时间倒序。
func (Work) GetWorksByAuthor(authorId int) (rows []Work, err error) {
	err = ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo").
		Where("authorId = ?", authorId).
		Order("updateTime DESC, id DESC").
		Find(&rows).Error
	if err != nil {
		Logf("get works by author err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDerived()
	}
	return
}

// AnonymizeForDarkRoom 彻底剥离小黑屋作品中的作者、担保人与审核者身份信息。
func (model Work) AnonymizeForDarkRoom() Work {
	model.AuthorId = 0
	model.AuthorName = "匿名社员"
	model.AuthorInfo = nil
	model.GuarantorId = 0
	model.GuarantorInfo = nil
	model.GuaranteedAt = nil
	model.SelfGuaranteed = false
	model.ReviewerId = 0
	model.ReviewNote = ""
	model.LastRemindAt = nil
	model.CanRemind = false
	model.RemindAvailableAt = nil
	model.Claimable = false
	return model
}

// GetDarkRoomWorksPage 分页获取小黑屋作品(仅 status = rejected),已做匿名脱敏。
func (Work) GetDarkRoomWorksPage(page, perPage int) (rows []Work, err error) {
	if page < 1 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 12
	}
	err = ConnInstance.Where("status = ?", WorkStatusRejected).
		Order("reviewTime DESC, updateTime DESC, id DESC").
		Offset((page - 1) * perPage).Limit(perPage).
		Find(&rows).Error
	if err != nil {
		Logf("get darkroom works err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDerived().AnonymizeForDarkRoom()
	}
	return
}

// GetDarkRoomWorksTotal 小黑屋作品总数(rejected)。
func (Work) GetDarkRoomWorksTotal() (total int64, err error) {
	err = ConnInstance.Model(&Work{}).Where("status = ?", WorkStatusRejected).Count(&total).Error
	return
}

// GetDarkRoomWorkInfo 获取单篇小黑屋作品(仅 status = rejected),已做匿名脱敏。
func (Work) GetDarkRoomWorkInfo(id int) (row Work, err error) {
	err = ConnInstance.Where("id = ? AND status = ?", id, WorkStatusRejected).First(&row).Error
	if err != nil {
		return Work{}, err
	}
	return row.FillDerived().AnonymizeForDarkRoom(), nil
}

// GetGuaranteeWorks 返回指定给当前社员担任担保人且待审核的作品列表。
func (Work) GetGuaranteeWorks(guarantorId int) (rows []Work, err error) {
	err = ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo").
		Where("guarantorId = ? AND status = ?", guarantorId, WorkStatusPending).
		Order("createTime DESC, id DESC").
		Find(&rows).Error
	if err != nil {
		Logf("get guarantee works err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDerived()
	}
	return
}

// GetAdminWorksPage 后台作品列表,支持按状态(空或 all 表示全部)过滤。
func (Work) GetAdminWorksPage(status string, page int) (rows []Work, err error) {
	if page < 1 {
		page = 1
	}
	q := ConnInstance.Preload("AuthorInfo").Preload("GuarantorInfo")
	if s := strings.ToLower(strings.TrimSpace(status)); s != "" && s != "all" {
		q = q.Where("status = ?", NormalizeWorkStatus(s))
	}
	err = q.Order("status = 'pending' DESC, createTime DESC, id DESC").
		Offset((page - 1) * 20).Limit(20).
		Find(&rows).Error
	if err != nil {
		Logf("get admin works err", "%v", err)
		return
	}
	for i := range rows {
		rows[i] = rows[i].FillDerived()
	}
	return
}

// GetAdminWorksTotal 后台作品总数,过滤条件与 GetAdminWorksPage 一致。
func (Work) GetAdminWorksTotal(status string) (total int64, err error) {
	q := ConnInstance.Model(&Work{})
	if s := strings.ToLower(strings.TrimSpace(status)); s != "" && s != "all" {
		q = q.Where("status = ?", NormalizeWorkStatus(s))
	}
	err = q.Count(&total).Error
	return
}

// CreateWork 新建投稿,初始状态由调用方决定(常规 pending,自审担保可为 approved)。
func (model Work) CreateWork(row Work) (insertId int) {
	now := time.Now()
	row.CreateTime = now
	row.UpdateTime = now
	if row.Status != WorkStatusApproved {
		row.Status = WorkStatusPending
		row.ReviewNote = ""
		row.ReviewerId = 0
		row.ReviewTime = nil
		row.GuaranteedAt = nil
	} else {
		row.ReviewTime = &now
		row.GuaranteedAt = &now
	}
	row.LastRemindAt = nil
	if row.Images == nil {
		row.Images = []string{}
	}
	if err := ConnInstance.Create(&row).Error; err != nil {
		Logf("create work err", "%v", err)
	}
	return row.Id
}

// UpdateWork 成员修改自己的作品:内容更新后重新进入待审核。
func (model Work) UpdateWork(row Work) (affectRows int64) {
	row.UpdateTime = time.Now()
	if row.Images == nil {
		row.Images = []string{}
	}
	db := ConnInstance.Model(&model).Where("id = ?", row.Id).Updates(map[string]interface{}{
		"title":        row.Title,
		"type":         row.Type,
		"description":  row.Description,
		"cover":        row.Cover,
		"audioUrl":     row.AudioUrl,
		"videoUrl":     row.VideoUrl,
		"images":       row.Images,
		"guarantorId":  row.GuarantorId,
		"guaranteedAt": nil,
		"lastRemindAt": nil,
		"status":       WorkStatusPending,
		"reviewNote":   "",
		"reviewerId":   0,
		"reviewTime":   nil,
		"updateTime":   row.UpdateTime,
	})
	if db.Error != nil {
		Logf("update work err", "%v", db.Error)
		return 0
	}
	return db.RowsAffected
}

// ReviewWork 管理员审核作品。
func (model Work) ReviewWork(id int, status string, note string, reviewerId int) (affectRows int64) {
	now := time.Now()
	db := ConnInstance.Model(&model).Where("id = ?", id).Updates(map[string]interface{}{
		"status":     NormalizeWorkStatus(status),
		"reviewNote": note,
		"reviewerId": reviewerId,
		"reviewTime": &now,
	})
	if db.Error != nil {
		Logf("review work err", "%v", db.Error)
		return 0
	}
	return db.RowsAffected
}

// GuaranteeReviewWork 社员以担保人身份(含作者自审自担保)审核作品。
func (model Work) GuaranteeReviewWork(id int, status string, note string, guarantorId int) (affectRows int64) {
	now := time.Now()
	norm := NormalizeWorkStatus(status)
	updates := map[string]interface{}{
		"status":      norm,
		"reviewNote":  note,
		"reviewerId":  guarantorId,
		"reviewTime":  &now,
		"guarantorId": guarantorId,
	}
	if norm == WorkStatusApproved {
		updates["guaranteedAt"] = &now
	} else {
		updates["guaranteedAt"] = nil
	}
	db := ConnInstance.Model(&model).Where("id = ?", id).Updates(updates)
	if db.Error != nil {
		Logf("guarantee review work err", "%v", db.Error)
		return 0
	}
	return db.RowsAffected
}

// TouchWorkRemind 记录催审核邮件发送时间。
func (model Work) TouchWorkRemind(id int, at time.Time) (affectRows int64) {
	db := ConnInstance.Model(&model).Where("id = ? AND status = ?", id, WorkStatusPending).
		Update("lastRemindAt", &at)
	if db.Error != nil {
		Logf("touch work remind err", "%v", db.Error)
		return 0
	}
	return db.RowsAffected
}

// ClaimWork 把无主的历史作品认领到当前成员名下。
// 只有已通过审核且 authorId=0 的作品可认领;条件更新保证并发认领时只有一人成功。
func (model Work) ClaimWork(id, userId int, nickname string) (affectRows int64) {
	now := time.Now()
	db := ConnInstance.Model(&model).
		Where("id = ? AND status = ? AND authorId = 0", id, WorkStatusApproved).
		Updates(map[string]interface{}{
			"authorId":   userId,
			"authorName": nickname,
			"claimTime":  &now,
			"updateTime": now,
		})
	if db.Error != nil {
		Logf("claim work err", "%v", db.Error)
		return 0
	}
	return db.RowsAffected
}

// RemoveWork 删除作品。
func (model Work) RemoveWork(id int) (affectRows int64) {
	db := ConnInstance.Delete(&Work{}, "id = ?", id)
	if db.Error != nil {
		Logf("remove work err", "%v", db.Error)
	}
	return db.RowsAffected
}
