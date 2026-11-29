package dispatcher

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"

	"github.com/DanielMino19/notifyhub/internal/config"
)

type emailDispatcher struct {
	host string
	port string
	user string
	pass string
}

func newEmailDispatcher(cfg *config.Config) Dispatcher {
	return &emailDispatcher{
		host: cfg.SMTPHost,
		port: cfg.SMTPPort,
		user: cfg.SMTPUser,
		pass: cfg.SMTPPass,
	}
}

func (d *emailDispatcher) Send(to, content string) error {
	addr := net.JoinHostPort(d.host, d.port)
	auth := smtp.PlainAuth("", d.user, d.pass, d.host)

	tlsCfg := &tls.Config{
		ServerName: d.host,
		MinVersion: tls.VersionTLS12,
	}

	conn, err := tls.Dial("tcp", addr, tlsCfg)
	if err != nil {
		// fallback to STARTTLS on port 587
		return d.sendSTARTTLS(addr, auth, to, content)
	}
	defer func() { _ = conn.Close() }()

	client, err := smtp.NewClient(conn, d.host)
	if err != nil {
		return fmt.Errorf("smtp client: %w", err)
	}
	defer func() { _ = client.Quit() }() // best effort: the message is already accepted or failed

	return d.deliver(client, auth, to, content)
}

func (d *emailDispatcher) sendSTARTTLS(addr string, auth smtp.Auth, to, content string) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("smtp dial: %w", err)
	}
	defer func() { _ = client.Quit() }() // best effort: the message is already accepted or failed

	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsCfg := &tls.Config{ServerName: d.host, MinVersion: tls.VersionTLS12}
		if err := client.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("starttls: %w", err)
		}
	}

	return d.deliver(client, auth, to, content)
}

func (d *emailDispatcher) deliver(client *smtp.Client, auth smtp.Auth, to, content string) error {
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := client.Mail(d.user); err != nil {
		return fmt.Errorf("smtp MAIL: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp RCPT: %w", err)
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: NotifyHub\r\n\r\n%s", d.user, to, content)
	if _, err := fmt.Fprint(wc, msg); err != nil {
		_ = wc.Close()
		return fmt.Errorf("smtp write: %w", err)
	}
	// The server only accepts the message when DATA is closed, so this error matters.
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp DATA close: %w", err)
	}
	return nil
}
