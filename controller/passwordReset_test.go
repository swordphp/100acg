package controller

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	. "happyblog/models"
)

func setupPasswordResetControllerDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "reset-controller.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&User{}, &PasswordReset{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	old := ConnInstance
	ConnInstance = db
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		ConnInstance = old
	})
	return db
}

func postForm(t *testing.T, values url.Values, handler gin.HandlerFunc) map[string]interface{} {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest("POST", "/", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.Request = req
	handler(c)
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return body
}

func TestResetPasswordWithValidToken(t *testing.T) {
	db := setupPasswordResetControllerDB(t)
	oldSalt := webConf["salt"]
	webConf["salt"] = "test-salt"
	t.Cleanup(func() { webConf["salt"] = oldSalt })

	user := User{AccountEmail: "reset-controller@example.com", EmailVerify: 1, AccountPassword: "old-hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	rawToken := "known-reset-token"
	sum := sha256.Sum256([]byte(rawToken))
	if err := (PasswordReset{}).CreatePasswordReset(user.Id, hex.EncodeToString(sum[:]), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create token: %v", err)
	}

	body := postForm(t, url.Values{"token": {rawToken}, "password": {"newpass123"}}, CAuth.ResetPassword)
	if code, _ := body["errNo"].(float64); code != 0 {
		t.Fatalf("reset failed: %v", body)
	}
	fresh, _ := new(User).GetUserById(user.Id)
	want := fmt.Sprintf("%x", md5.Sum([]byte("newpass123"+"test-salt")))
	if fresh.AccountPassword != want {
		t.Fatalf("password hash not updated: got %q want %q", fresh.AccountPassword, want)
	}

	// 同一个令牌不能使用第二次
	body = postForm(t, url.Values{"token": {rawToken}, "password": {"another123"}}, CAuth.ResetPassword)
	if code, _ := body["errNo"].(float64); code == 0 {
		t.Fatalf("used token should be rejected: %v", body)
	}
}

func TestForgotPasswordIsGenericAndThrottled(t *testing.T) {
	db := setupPasswordResetControllerDB(t)
	oldSalt := webConf["salt"]
	webConf["salt"] = "test-salt"
	t.Cleanup(func() { webConf["salt"] = oldSalt })

	user := User{AccountEmail: "forgot-controller@example.com", EmailVerify: 1, AccountPassword: "x"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	body := postForm(t, url.Values{"email": {"forgot-controller@example.com"}}, CAuth.ForgotPassword)
	if code, _ := body["errNo"].(float64); code != 0 {
		t.Fatalf("forgot failed: %v", body)
	}
	var count int64
	db.Model(&PasswordReset{}).Count(&count)
	if count != 1 {
		t.Fatalf("want 1 token, got %d", count)
	}

	// 冷却期内重复请求不新增令牌
	postForm(t, url.Values{"email": {"forgot-controller@example.com"}}, CAuth.ForgotPassword)
	db.Model(&PasswordReset{}).Count(&count)
	if count != 1 {
		t.Fatalf("cooldown should not create new token, got %d", count)
	}

	// 未注册邮箱同样返回成功,不暴露账号是否存在
	body = postForm(t, url.Values{"email": {"nobody@example.com"}}, CAuth.ForgotPassword)
	if code, _ := body["errNo"].(float64); code != 0 {
		t.Fatalf("unknown email should still succeed: %v", body)
	}
}

func TestAdminResetPasswordSetsDefault(t *testing.T) {
	db := setupPasswordResetControllerDB(t)
	oldSalt := webConf["salt"]
	webConf["salt"] = "test-salt"
	t.Cleanup(func() { webConf["salt"] = oldSalt })

	user := User{AccountEmail: "admin-reset@example.com", EmailVerify: 1, AccountPassword: "old-hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	sum := sha256.Sum256([]byte("pending-token"))
	if err := (PasswordReset{}).CreatePasswordReset(user.Id, hex.EncodeToString(sum[:]), time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("create token: %v", err)
	}

	body := postForm(t, url.Values{"id": {fmt.Sprint(user.Id)}}, CAdminApi.UserResetPassword)
	if code, _ := body["errNo"].(float64); code != 0 {
		t.Fatalf("admin reset failed: %v", body)
	}
	fresh, _ := new(User).GetUserById(user.Id)
	want := fmt.Sprintf("%x", md5.Sum([]byte("100acg.cc"+"test-salt")))
	if fresh.AccountPassword != want {
		t.Fatalf("password should be default reset value, got %q", fresh.AccountPassword)
	}
	var count int64
	db.Model(&PasswordReset{}).Count(&count)
	if count != 0 {
		t.Fatalf("pending reset tokens should be cleared, got %d", count)
	}

	body = postForm(t, url.Values{"id": {"999999"}}, CAdminApi.UserResetPassword)
	if code, _ := body["errNo"].(float64); code == 0 {
		t.Fatalf("unknown user should fail: %v", body)
	}
}
