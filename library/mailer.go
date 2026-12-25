package library

import (
    "crypto/tls"
    "encoding/base64"
    "errors"
    "mime"
    "net/smtp"
    "strconv"
    "strings"
)

// SMTPConfigured 判断发信服务是否已配置(至少填了 host)
func SMTPConfigured(conf map[string]string) bool {
    return strings.TrimSpace(conf["smtp.host"]) != ""
}

type smtpConfig struct {
    host     string
    port     string
    user     string
    pass     string
    from     string
    fromName string
    secure   bool
}

func smtpFromConf(conf map[string]string) smtpConfig {
    port := strings.TrimSpace(conf["smtp.port"])
    if port == "" {
        port = "465"
    }
    from := strings.TrimSpace(conf["smtp.from"])
    if from == "" {
        from = strings.TrimSpace(conf["smtp.user"])
    }
    secure := conf["smtp.secure"] == "1" || strings.EqualFold(conf["smtp.secure"], "true")
    return smtpConfig{
        host:     strings.TrimSpace(conf["smtp.host"]),
        port:     port,
        user:     strings.TrimSpace(conf["smtp.user"]),
        pass:     conf["smtp.password"],
        from:     from,
        fromName: strings.TrimSpace(conf["smtp.fromname"]),
        secure:   secure,
    }
}

// isASCII 判断字符串是否全为 ASCII(用于决定是否对主题做 MIME 编码)
func isASCII(s string) bool {
    for _, r := range s {
        if r > 127 {
            return false
        }
    }
    return true
}

// buildMessage 组装一封纯文本 UTF-8 邮件(正文 base64,主题按需编码)
func buildMessage(cfg smtpConfig, to, subject, body string) string {
    fromHeader := cfg.from
    if cfg.fromName != "" {
        fromHeader = mime.BEncoding.Encode("UTF-8", cfg.fromName) + " <" + cfg.from + ">"
    }
    subjectHeader := subject
    if !isASCII(subject) {
        subjectHeader = mime.BEncoding.Encode("UTF-8", subject)
    }
    var b strings.Builder
    b.WriteString("From: " + fromHeader + "\r\n")
    b.WriteString("To: " + to + "\r\n")
    b.WriteString("Subject: " + subjectHeader + "\r\n")
    b.WriteString("MIME-Version: 1.0\r\n")
    b.WriteString("Content-Type: text/plain; charset=\"UTF-8\"\r\n")
    b.WriteString("Content-Transfer-Encoding: base64\r\n")
    b.WriteString("\r\n")
    b.WriteString(base64.StdEncoding.EncodeToString([]byte(body)))
    b.WriteString("\r\n")
    return b.String()
}

// sendMail 发送一封邮件,支持隐式 TLS(465)与 STARTTLS(587)
func sendMail(cfg smtpConfig, to, subject, body string) error {
    if cfg.host == "" {
        return errors.New("邮件服务未配置")
    }
    addr := cfg.host + ":" + cfg.port
    var auth smtp.Auth
    if cfg.user != "" {
        auth = smtp.PlainAuth("", cfg.user, cfg.pass, cfg.host)
    }
    msg := []byte(buildMessage(cfg, to, subject, body))

    if cfg.secure {
        // 隐式 TLS(常见于 465 端口)
        conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: cfg.host})
        if err != nil {
            return err
        }
        defer conn.Close()
        client, err := smtp.NewClient(conn, cfg.host)
        if err != nil {
            return err
        }
        if auth != nil {
            if err := client.Auth(auth); err != nil {
                return err
            }
        }
        if err := client.Mail(cfg.from); err != nil {
            return err
        }
        if err := client.Rcpt(to); err != nil {
            return err
        }
        w, err := client.Data()
        if err != nil {
            return err
        }
        if _, err := w.Write(msg); err != nil {
            return err
        }
        if err := w.Close(); err != nil {
            return err
        }
        return client.Quit()
    }

    // 明文 + STARTTLS(smtp.SendMail 在服务器支持时自动升级)
    return smtp.SendMail(addr, auth, cfg.from, []string{to}, msg)
}

// SendPasswordReset 发送找回密码邮件,正文包含一次性重置链接。
func SendPasswordReset(conf map[string]string, to, link string, validMinutes int) error {
    if !SMTPConfigured(conf) {
        return errors.New("邮件服务未配置")
    }
    siteName := strings.TrimSpace(conf["sitename"])
    if siteName == "" {
        siteName = "100ACG"
    }
    subject := siteName + " 找回密码"
    body := "您好!\r\n\r\n我们收到了重置 " + siteName + " 账号密码的请求。\r\n\r\n" +
        "请在 " + strconv.Itoa(validMinutes) + " 分钟内打开下面的链接,设置新密码:\r\n\r\n" +
        link + "\r\n\r\n" +
        "该链接只能使用一次。如果不是您本人操作,请忽略本邮件,您的密码不会被修改。\r\n"
    return sendMail(smtpFromConf(conf), to, subject, body)
}

// SendJoinVerification 发送入伙验证邮件,正文包含一次性验证链接。
func SendJoinVerification(conf map[string]string, to, inviter, link string, validHours int) error {
    if !SMTPConfigured(conf) {
        return errors.New("邮件服务未配置")
    }
    siteName := strings.TrimSpace(conf["sitename"])
    if siteName == "" {
        siteName = "100ACG"
    }
    if inviter == "" {
        inviter = "社团成员"
    }
    subject := siteName + " 入伙验证"
    body := "您好!\r\n\r\n" + inviter + " 同意了你加入 " + siteName + " 的申请。\r\n\r\n" +
        "请在 " + strconv.Itoa(validHours) + " 小时内打开下面的链接完成验证,验证后即可登录:\r\n\r\n" +
        link + "\r\n\r\n" +
        "该链接只能使用一次。如果不是您本人申请,请忽略本邮件。\r\n"
    return sendMail(smtpFromConf(conf), to, subject, body)
}

// SendWorkReviewNotify 发送作品待审核/催审核通知邮件。
// isRemind 为 true 时使用催审核标题与文案。
func SendWorkReviewNotify(conf map[string]string, to, workTitle, authorName, guarantorName, siteURL string, isRemind bool) error {
	if !SMTPConfigured(conf) {
		return errors.New("邮件服务未配置")
	}
	siteName := strings.TrimSpace(conf["sitename"])
	if siteName == "" {
		siteName = "100ACG"
	}
	if authorName == "" {
		authorName = "社员"
	}
	var subject string
	var intro string
	if isRemind {
		subject = siteName + " 催审核：" + workTitle
		intro = "作者 " + authorName + " 催促审核以下待审核作品（已超过 12 小时未处理）："
	} else {
		subject = siteName + " 新作品待审核：" + workTitle
		intro = "社员 " + authorName + " 提交了新作品，请及时审核："
	}
	guarantorLine := "担保人：未指定（需管理员审核）\r\n"
	if guarantorName != "" {
		guarantorLine = "担保人：" + guarantorName + "\r\n"
	}
	linkLine := ""
	if strings.TrimSpace(siteURL) != "" {
		linkLine = "\r\n请前往查看并审核：\r\n" + strings.TrimRight(siteURL, "/") + "/member/works\r\n"
	}
	body := "您好！\r\n\r\n" + intro + "\r\n\r\n" +
		"作品标题：" + workTitle + "\r\n" +
		"作者：" + authorName + "\r\n" +
		guarantorLine +
		linkLine +
		"\r\n（如果是您指定的担保作品，请在「我的空间 → 我的作品 → 待我担保审核」处理；管理员也可在后台「作品审核」中处理。）\r\n"
	return sendMail(smtpFromConf(conf), to, subject, body)
}

// SendVerificationCode 发送注册验证口令邮件(口令为两个动漫角色名)
func SendVerificationCode(conf map[string]string, to, code string) error {
    if !SMTPConfigured(conf) {
        return errors.New("邮件服务未配置")
    }
    siteName := strings.TrimSpace(conf["sitename"])
    if siteName == "" {
        siteName = "100ACG"
    }
    subject := siteName + " 注册验证角色"
    body := "您好!\r\n\r\n您正在注册 " + siteName +
        ",本次验证角色为:" + code + "\r\n\r\n" +
        "请在注册页填写这两个角色名(如:古河渚 康娜),10 分钟内有效,请勿泄露给他人。\r\n\r\n" +
        "如果不是您本人操作,请忽略本邮件。\r\n"
    return sendMail(smtpFromConf(conf), to, subject, body)
}
