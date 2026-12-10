package controller

import (
    "strconv"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    . "happyblog/models"
)

// 管理端:活动(时间轴)的增删改查

func (ctrl AdminApiController) Activities(c *gin.Context) {
    rows, err := new(Activity).GetActivities()
    if err != nil {
        respFail(c, errCodeServer, "get activities error")
        return
    }
    respOK(c, rows)
}

func (ctrl AdminApiController) ActivitySave(c *gin.Context) {
    var form struct {
        Id        int    `form:"id" json:"id"`
        Title     string `form:"title" json:"title"`
        Cover     string `form:"cover" json:"cover"`
        Summary   string `form:"summary" json:"summary"`
        Content   string `form:"content" json:"content"`
        Location  string `form:"location" json:"location"`
        StartTime string `form:"startTime" json:"startTime"`
    }
    _ = c.ShouldBind(&form)

    title := strings.TrimSpace(form.Title)
    if title == "" {
        respFail(c, errCodeParam, "活动标题不能为空")
        return
    }
    start, err := parseActivityTime(strings.TrimSpace(form.StartTime))
    if err != nil {
        respFail(c, errCodeParam, "活动时间格式不正确")
        return
    }

    row := Activity{
        Id:        form.Id,
        Title:     title,
        Cover:     strings.TrimSpace(form.Cover),
        Summary:   strings.TrimSpace(form.Summary),
        Content:   form.Content,
        Location:  strings.TrimSpace(form.Location),
        StartTime: start,
    }
    if row.Id > 0 {
        if _, err := new(Activity).GetActivityById(row.Id); err != nil {
            respFail(c, errCodeNotFound, "活动不存在")
            return
        }
        if err := new(Activity).UpdateActivity(row); err != nil {
            respFail(c, errCodeServer, "保存失败: "+err.Error())
            return
        }
        respOK(c, nil)
        return
    }
    id, err := new(Activity).CreateActivity(row)
    if err != nil {
        respFail(c, errCodeServer, "保存失败: "+err.Error())
        return
    }
    respOK(c, gin.H{"id": id})
}

func (ctrl AdminApiController) ActivityRemove(c *gin.Context) {
    id, _ := strconv.Atoi(c.DefaultPostForm("id", "0"))
    if id <= 0 {
        respFail(c, errCodeParam, "参数错误")
        return
    }
    if err := new(Activity).RemoveActivity(id); err != nil {
        respFail(c, errCodeServer, "删除失败: "+err.Error())
        return
    }
    respOK(c, nil)
}

// parseActivityTime 兼容前端 datetime 输入与 RFC3339
func parseActivityTime(s string) (time.Time, error) {
    layouts := []string{
        time.RFC3339,
        "2006-01-02T15:04:05",
        "2006-01-02T15:04",
        "2006-01-02 15:04:05",
        "2006-01-02 15:04",
        "2006-01-02",
    }
    var lastErr error
    for _, layout := range layouts {
        if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
            return t, nil
        } else {
            lastErr = err
        }
    }
    return time.Time{}, lastErr
}
