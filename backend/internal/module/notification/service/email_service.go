package service

import (
	"fmt"
	"net/smtp"
	"strings"

	"github.com/job-match/backend/internal/config"
	"go.uber.org/zap"
)

type EmailService struct {
	cfg    config.MailConfig
	logger *zap.Logger
}

func NewEmailService(cfg config.MailConfig, logger *zap.Logger) *EmailService {
	return &EmailService{cfg: cfg, logger: logger}
}

func (s *EmailService) SendEmail(to []string, subject, body string) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	// Create raw email message header and body
	msg := []byte(strings.Join([]string{
		"To: " + strings.Join(to, ","),
		"From: " + s.cfg.From,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n"))

	// In dev environment, auth is nil
	var auth smtp.Auth = nil

	err := smtp.SendMail(addr, auth, s.cfg.From, to, msg)
	if err != nil {
		s.logger.Error("failed to send email", zap.Error(err), zap.Strings("to", to))
		return err
	}
	s.logger.Info("email sent successfully", zap.Strings("to", to), zap.String("subject", subject))
	return nil
}

func (s *EmailService) SendWelcomeEmail(toEmail, firstName, token string) error {
	subject := "Bem-vindo ao JobMatch! Ative sua conta"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<style>
		body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: #f6f9fc; margin: 0; padding: 0; color: #333; }
		.container { max-width: 600px; margin: 40px auto; background: #ffffff; border-radius: 12px; box-shadow: 0 4px 12px rgba(0,0,0,0.05); overflow: hidden; }
		.header { background: linear-gradient(135deg, #7c3aed, #4f46e5); padding: 30px; text-align: center; color: #ffffff; }
		.header h1 { margin: 0; font-size: 24px; font-weight: 600; }
		.content { padding: 40px 30px; line-height: 1.6; }
		.content p { font-size: 16px; margin: 0 0 20px 0; }
		.btn { display: inline-block; padding: 12px 24px; background: #7c3aed; color: #ffffff; text-decoration: none; border-radius: 6px; font-weight: 600; text-align: center; margin: 20px 0; }
		.footer { background: #f8fafc; padding: 20px; text-align: center; font-size: 12px; color: #64748b; border-top: 1px solid #e2e8f0; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>Ative sua conta no JobMatch 💜</h1>
		</div>
		<div class="content">
			<p>Olá, <strong>%s</strong>!</p>
			<p>Ficamos felizes em ver você por aqui. O JobMatch é a plataforma de recrutamento técnico onde você preenche o perfil uma única vez e deixa que nosso motor de triagem automatizada encontre as melhores vagas para você.</p>
			<p>Para concluir seu cadastro e ter acesso às vagas e matches, confirme seu e-mail clicando no botão abaixo:</p>
			<div style="text-align: center;">
				<a href="http://localhost:3001/auth/verify-email?token=%s" class="btn" style="color: #ffffff;">Confirmar E-mail</a>
			</div>
			<p>Se o botão não funcionar, copie e cole o seguinte endereço no seu navegador:</p>
			<p style="word-break: break-all; font-size: 14px; color: #64748b;">http://localhost:3001/auth/verify-email?token=%s</p>
		</div>
		<div class="footer">
			<p>© 2026 JobMatch. Todos os direitos reservados. Protocolo Open-Source.</p>
		</div>
	</div>
</body>
</html>
`, firstName, token, token)

	return s.SendWelcomeEmailRaw(toEmail, subject, body)
}

// Wrapper specifically for welcome email raw content, or we can just call SendEmail directly
func (s *EmailService) SendWelcomeEmailRaw(toEmail, subject, body string) error {
	return s.SendEmail([]string{toEmail}, subject, body)
}

func (s *EmailService) SendMatchCreatedEmail(candidateName, candidateEmail, companyName, companyEmail, jobTitle string) error {
	subject := "💜 Você tem um novo Match no JobMatch!"

	// Email for candidate
	candidateBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<style>
		body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: #f6f9fc; margin: 0; padding: 0; color: #333; }
		.container { max-width: 600px; margin: 40px auto; background: #ffffff; border-radius: 12px; box-shadow: 0 4px 12px rgba(0,0,0,0.05); overflow: hidden; }
		.header { background: linear-gradient(135deg, #7c3aed, #4f46e5); padding: 30px; text-align: center; color: #ffffff; }
		.header h1 { margin: 0; font-size: 24px; font-weight: 600; }
		.content { padding: 40px 30px; line-height: 1.6; }
		.content p { font-size: 16px; margin: 0 0 20px 0; }
		.info-box { background: #f8fafc; border-left: 4px solid #7c3aed; padding: 20px; border-radius: 0 8px 8px 0; margin: 20px 0; }
		.info-box p { margin: 5px 0; font-size: 15px; }
		.btn { display: inline-block; padding: 12px 24px; background: #7c3aed; color: #ffffff; text-decoration: none; border-radius: 6px; font-weight: 600; text-align: center; margin: 20px 0; }
		.footer { background: #f8fafc; padding: 20px; text-align: center; font-size: 12px; color: #64748b; border-top: 1px solid #e2e8f0; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>Deu Match! 💜</h1>
		</div>
		<div class="content">
			<p>Olá, <strong>%s</strong>!</p>
			<p>Temos ótimas notícias! A empresa <strong>%s</strong> se interessou pelo seu perfil para a vaga de <strong>%s</strong>, e como você também demonstrou interesse, ocorreu um <strong>Match Mútuo</strong>!</p>
			<p>Aqui estão os detalhes da oportunidade e o contato do recrutador para que vocês possam iniciar o contato:</p>
			<div class="info-box">
				<p><strong>Vaga:</strong> %s</p>
				<p><strong>Empresa:</strong> %s</p>
				<p><strong>E-mail de Contato:</strong> <a href="mailto:%s">%s</a></p>
			</div>
			<p>Boa sorte no processo seletivo!</p>
			<div style="text-align: center;">
				<a href="http://localhost:3001/app/dashboard" class="btn" style="color: #ffffff;">Acessar Meu Painel</a>
			</div>
		</div>
		<div class="footer">
			<p>© 2026 JobMatch. Todos os direitos reservados. Protocolo Open-Source.</p>
		</div>
	</div>
</body>
</html>
`, candidateName, companyName, jobTitle, jobTitle, companyName, companyEmail, companyEmail)

	// Send to candidate
	if err := s.SendEmail([]string{candidateEmail}, subject, candidateBody); err != nil {
		s.logger.Error("failed to send match email to candidate", zap.Error(err), zap.String("candidate", candidateEmail))
	}

	// Email for company
	companyBody := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
	<style>
		body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: #f6f9fc; margin: 0; padding: 0; color: #333; }
		.container { max-width: 600px; margin: 40px auto; background: #ffffff; border-radius: 12px; box-shadow: 0 4px 12px rgba(0,0,0,0.05); overflow: hidden; }
		.header { background: linear-gradient(135deg, #7c3aed, #4f46e5); padding: 30px; text-align: center; color: #ffffff; }
		.header h1 { margin: 0; font-size: 24px; font-weight: 600; }
		.content { padding: 40px 30px; line-height: 1.6; }
		.content p { font-size: 16px; margin: 0 0 20px 0; }
		.info-box { background: #f8fafc; border-left: 4px solid #7c3aed; padding: 20px; border-radius: 0 8px 8px 0; margin: 20px 0; }
		.info-box p { margin: 5px 0; font-size: 15px; }
		.btn { display: inline-block; padding: 12px 24px; background: #7c3aed; color: #ffffff; text-decoration: none; border-radius: 6px; font-weight: 600; text-align: center; margin: 20px 0; }
		.footer { background: #f8fafc; padding: 20px; text-align: center; font-size: 12px; color: #64748b; border-top: 1px solid #e2e8f0; }
	</style>
</head>
<body>
	<div class="container">
		<div class="header">
			<h1>Novo Match da Vaga! 💜</h1>
		</div>
		<div class="content">
			<p>Olá, recrutador(a) da <strong>%s</strong>!</p>
			<p>O candidato <strong>%s</strong> curtiu de volta a sua vaga para <strong>%s</strong>! O match mútuo foi consolidado.</p>
			<p>Agora você já pode entrar em contato com o candidato diretamente:</p>
			<div class="info-box">
				<p><strong>Candidato:</strong> %s</p>
				<p><strong>Vaga:</strong> %s</p>
				<p><strong>E-mail do Candidato:</strong> <a href="mailto:%s">%s</a></p>
			</div>
			<div style="text-align: center;">
				<a href="http://localhost:3001/app/company/jobs" class="btn" style="color: #ffffff;">Acessar Painel de Vagas</a>
			</div>
		</div>
		<div class="footer">
			<p>© 2026 JobMatch. Todos os direitos reservados. Protocolo Open-Source.</p>
		</div>
	</div>
</body>
</html>
`, companyName, candidateName, jobTitle, candidateName, jobTitle, candidateEmail, candidateEmail)

	// Send to company
	return s.SendEmail([]string{companyEmail}, subject, companyBody)
}
