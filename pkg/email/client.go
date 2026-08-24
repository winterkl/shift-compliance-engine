package email

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"html/template"
	"io"

	"gopkg.in/gomail.v2"
)

type SmtpClient struct {
	user   string
	dialer *gomail.Dialer
}

func NewSmtpClient(host, user, pass string, port int) *SmtpClient {
	d := gomail.NewDialer(host, port, user, pass)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	return &SmtpClient{
		user:   user,
		dialer: d,
	}
}

type IMailData interface {
	GetHeaders() map[string][]string
	GetAttachments() map[string]io.Reader
	GetContentType() string
	GetBody() string
}

func (c *SmtpClient) SendMail(message, subject string, emails ...string) error {

	m := gomail.NewMessage()
	m.SetHeader("From", c.user)
	m.SetHeader("Subject", subject)
	m.SetHeader("To", emails...)

	m.SetBody("text", message)
	if err := c.dialer.DialAndSend(m); err != nil {
		return fmt.Errorf("DialAndSend: %w", err)
	}
	return nil
}

func (c *SmtpClient) SendMailV2(iData IMailData) error {
	m := gomail.NewMessage()

	m.SetHeader("From", c.user)
	m.SetHeaders(iData.GetHeaders())

	m.SetBody(iData.GetContentType(), iData.GetBody())

	// Цикл по всем вложениям
	for filename, data := range iData.GetAttachments() {
		m.Attach(filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := io.Copy(w, data)
			return err
		}))
	}

	if err := c.dialer.DialAndSend(m); err != nil {
		return fmt.Errorf("DialAndSend: %w", err)
	}
	return nil
}

func ParseTemplateHTML(fileName string, data any) (*bytes.Buffer, error) {
	tmpl, err := template.ParseFiles(fileName)
	if err != nil {
		return nil, err
	}
	buffer := &bytes.Buffer{}
	if err = tmpl.Execute(buffer, data); err != nil {
		return nil, err
	}
	return buffer, nil
}

func ParseTemplateString(tmplContent string, data any) (*bytes.Buffer, error) {
	tmpl, err := template.New("mail").Parse(tmplContent)
	if err != nil {
		return nil, err
	}

	buffer := &bytes.Buffer{}
	if err = tmpl.Execute(buffer, data); err != nil {
		return nil, err
	}
	return buffer, nil
}
