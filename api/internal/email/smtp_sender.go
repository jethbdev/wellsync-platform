package email

import (
	"bytes"
	"html/template"

	"github.com/jethbdev/speck-api/internal/config"
	gomail "gopkg.in/gomail.v2"
)

type SMTPSender struct {
	host     string
	port     int
	username string
	password string
	from     string
}

func NewSMTPSender(cfg config.Config) *SMTPSender {
	return &SMTPSender{
		host:     cfg.SMTPHost,
		port:     cfg.SMTPPort,
		username: cfg.SMTPUsername,
		password: cfg.SMTPPassword,
		from:     cfg.SMTPFrom,
	}
}

func (s *SMTPSender) SendProjectInvitation(to string, data InvitationEmailData) error {

	tmpl, err := template.ParseFiles("internal/email/templates/project_invite.html")
	if err != nil {
		return err
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		return err
	}

	m := gomail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "You're invited to join a project")
	m.SetBody("text/html", body.String())

	d := gomail.NewDialer(
		s.host,
		s.port,
		s.username,
		s.password,
	)

	if err := d.DialAndSend(m); err != nil {
		return err
	}

	return nil
}
