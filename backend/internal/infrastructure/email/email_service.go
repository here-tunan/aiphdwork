package email

import (
	"fmt"

	"phd-job-platform/internal/infrastructure/config"

	"github.com/aliyun/alibaba-cloud-sdk-go/services/dm"
)

// EmailService handles email sending operations via Aliyun DirectMail
type EmailService struct {
	client *dm.Client
	config *config.EmailConfig
}

// EmailTemplate represents an email message template
type EmailTemplate struct {
	Subject string
	Body    string
}

// VerificationEmailData contains data for verification email templates
type VerificationEmailData struct {
	UserName    string
	VerifyURL   string
	CompanyName string
}

// NewEmailService creates a new email service instance
func NewEmailService(cfg *config.EmailConfig) (*EmailService, error) {
	if cfg.FromEmail == "" || cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		return nil, fmt.Errorf("email configuration is incomplete: need FROM_EMAIL, ALIYUN_ACCESS_KEY_ID and ALIYUN_ACCESS_KEY_SECRET")
	}

	// 使用阿里云AccessKey创建DirectMail客户端
	client, err := dm.NewClientWithAccessKey("cn-hangzhou", cfg.AccessKeyID, cfg.AccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("failed to create DirectMail client: %w", err)
	}

	return &EmailService{
		client: client,
		config: cfg,
	}, nil
}

// SendVerificationEmail sends an email verification message
func (s *EmailService) SendVerificationEmail(toEmail, toName, verifyURL string) error {
	template := s.getVerificationEmailTemplate(VerificationEmailData{
		UserName:    toName,
		VerifyURL:   verifyURL,
		CompanyName: "博士求职平台",
	})

	request := dm.CreateSingleSendMailRequest()
	request.Scheme = "https"
	request.AccountName = s.config.FromEmail
	request.FromAlias = s.config.FromName
	request.AddressType = "1"
	request.ToAddress = toEmail
	request.Subject = template.Subject
	request.HtmlBody = template.Body
	request.ReplyToAddress = "false"
	request.ClickTrace = "0"

	_, err := s.client.SingleSendMail(request)
	if err != nil {
		return fmt.Errorf("failed to send verification email: %w", err)
	}

	return nil
}

// SendPasswordResetEmail sends a password reset email
func (s *EmailService) SendPasswordResetEmail(toEmail, toName, resetURL string) error {
	template := s.getPasswordResetEmailTemplate(VerificationEmailData{
		UserName:    toName,
		VerifyURL:   resetURL,
		CompanyName: "博士求职平台",
	})

	request := dm.CreateSingleSendMailRequest()
	request.Scheme = "https"
	request.AccountName = s.config.FromEmail
	request.FromAlias = s.config.FromName
	request.AddressType = "1"
	request.ToAddress = toEmail
	request.Subject = template.Subject
	request.HtmlBody = template.Body
	request.ReplyToAddress = "false"
	request.ClickTrace = "0"

	_, err := s.client.SingleSendMail(request)
	if err != nil {
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	return nil
}

func (s *EmailService) getVerificationEmailTemplate(data VerificationEmailData) EmailTemplate {
	subject := fmt.Sprintf("验证您的%s账户", data.CompanyName)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>邮箱验证</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #2563eb; color: white; padding: 20px; text-align: center; }
        .content { background: #f8fafc; padding: 30px; }
        .button { display: inline-block; background: #2563eb; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { background: #e2e8f0; padding: 20px; text-align: center; font-size: 12px; color: #64748b; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>%s</h1>
        </div>
        <div class="content">
            <h2>您好，%s！</h2>
            <p>感谢您注册%s账户。为了完成注册流程，请点击下面的按钮验证您的邮箱地址：</p>
            <div style="text-align: center;">
                <a href="%s" class="button">验证邮箱</a>
            </div>
            <p>如果上面的按钮无法点击，请复制下面的链接到浏览器地址栏：</p>
            <p style="background: #f1f5f9; padding: 10px; border-radius: 3px; word-break: break-all;">%s</p>
            <p><strong>注意：</strong>此验证链接将在24小时后过期。</p>
            <p>如果您没有注册此账户，请忽略此邮件。</p>
        </div>
        <div class="footer">
            <p>此邮件由系统自动发送，请勿回复。</p>
            <p>&copy; 2025 %s. 保留所有权利。</p>
        </div>
    </div>
</body>
</html>`, data.CompanyName, data.UserName, data.CompanyName, data.VerifyURL, data.VerifyURL, data.CompanyName)

	return EmailTemplate{
		Subject: subject,
		Body:    body,
	}
}

func (s *EmailService) getPasswordResetEmailTemplate(data VerificationEmailData) EmailTemplate {
	subject := fmt.Sprintf("重置您的%s账户密码", data.CompanyName)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>密码重置</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #dc2626; color: white; padding: 20px; text-align: center; }
        .content { background: #f8fafc; padding: 30px; }
        .button { display: inline-block; background: #dc2626; color: white; padding: 12px 30px; text-decoration: none; border-radius: 5px; margin: 20px 0; }
        .footer { background: #e2e8f0; padding: 20px; text-align: center; font-size: 12px; color: #64748b; }
        .warning { background: #fef2f2; border-left: 4px solid #dc2626; padding: 15px; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>密码重置</h1>
        </div>
        <div class="content">
            <h2>您好，%s！</h2>
            <p>我们收到了重置您%s账户密码的请求。如果这是您本人操作，请点击下面的按钮重置密码：</p>
            <div style="text-align: center;">
                <a href="%s" class="button">重置密码</a>
            </div>
            <p>如果上面的按钮无法点击，请复制下面的链接到浏览器地址栏：</p>
            <p style="background: #f1f5f9; padding: 10px; border-radius: 3px; word-break: break-all;">%s</p>
            <div class="warning">
                <p><strong>安全提醒：</strong></p>
                <ul>
                    <li>此重置链接将在1小时后过期</li>
                    <li>重置链接只能使用一次</li>
                    <li>如果您没有请求重置密码，请立即联系我们</li>
                </ul>
            </div>
            <p>如果您没有请求重置密码，请忽略此邮件，您的密码将保持不变。</p>
        </div>
        <div class="footer">
            <p>此邮件由系统自动发送，请勿回复。</p>
            <p>&copy; 2024 %s. 保留所有权利。</p>
        </div>
    </div>
</body>
</html>`, data.UserName, data.CompanyName, data.VerifyURL, data.VerifyURL, data.CompanyName)

	return EmailTemplate{
		Subject: subject,
		Body:    body,
	}
}

// SendWelcomeEmail sends a welcome message to new users
func (s *EmailService) SendWelcomeEmail(toEmail, toName string) error {
	subject := fmt.Sprintf("欢迎加入%s！", s.config.FromName)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>欢迎</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #059669; color: white; padding: 20px; text-align: center; }
        .content { background: #f8fafc; padding: 30px; }
        .footer { background: #e2e8f0; padding: 20px; text-align: center; font-size: 12px; color: #64748b; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>欢迎加入博士求职平台！</h1>
        </div>
        <div class="content">
            <h2>您好，%s！</h2>
            <p>恭喜您成功注册博士求职平台账户！您的邮箱已经验证成功。</p>
            <p>现在您可以：</p>
            <ul>
                <li>完善个人资料</li>
                <li>浏览最新的博士职位</li>
                <li>申请感兴趣的职位</li>
                <li>与优秀企业建立联系</li>
            </ul>
            <p>如有任何问题，请随时联系我们的客服团队。</p>
            <p>祝您求职顺利！</p>
        </div>
        <div class="footer">
            <p>此邮件由系统自动发送，请勿回复。</p>
            <p>&copy; 2024 博士求职平台. 保留所有权利。</p>
        </div>
    </div>
</body>
</html>`, toName)

	request := dm.CreateSingleSendMailRequest()
	request.Scheme = "https"
	request.AccountName = s.config.FromEmail
	request.FromAlias = s.config.FromName
	request.AddressType = "1"
	request.ToAddress = toEmail
	request.Subject = subject
	request.HtmlBody = body
	request.ReplyToAddress = "false"
	request.ClickTrace = "0"

	_, err := s.client.SingleSendMail(request)
	if err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	return nil
}

// GetClient returns the underlying DirectMail client
func (s *EmailService) GetClient() *dm.Client {
	return s.client
}

// GetSenderInfo returns the configured sender email and name
func (s *EmailService) GetSenderInfo() (string, string) {
	return s.config.FromEmail, s.config.FromName
}

// IsConfigured returns true if the email service is properly configured
func (s *EmailService) IsConfigured() bool {
	return s.config.SMTPHost != "" && s.config.SMTPUsername != "" && s.config.SMTPPassword != ""
}
