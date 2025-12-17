// SPDX-License-Identifier: MIT
package mail

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

type Client struct {
	cfg     *Config
	queue   chan *Message
	workers int
	retry   int
}

func New(cfg *Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	c := &Client{
		cfg:     cfg,
		queue:   make(chan *Message, 100),
		workers: 2,
		retry:   3,
	}
	c.startWorkers()
	return c
}

func (c *Client) Send(ctx context.Context, msg *Message) error {
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)

	headers := textproto.MIMEHeader{}
	headers.Set("From", c.cfg.From)
	headers.Set("To", strings.Join(msg.To, ","))
	headers.Set("Subject", mime.QEncoding.Encode("utf-8", msg.Subject))
	headers.Set("MIME-Version", "1.0")
	headers.Set("Content-Type", "multipart/mixed; boundary="+writer.Boundary())

	for k, v := range headers {
		fmt.Fprintf(buf, "%s: %s\r\n", k, v[0])
	}
	buf.WriteString("\r\n")

	alt, _ := writer.CreatePart(textproto.MIMEHeader{
		"Content-Type": []string{"multipart/alternative; boundary=alt"},
	})

	p, _ := multipart.NewWriter(alt).CreatePart(textproto.MIMEHeader{
		"Content-Type":              []string{"text/plain; charset=utf-8"},
		"Content-Transfer-Encoding": []string{"quoted-printable"},
	})
	qp := quotedprintable.NewWriter(p)
	qp.Write([]byte(msg.TextBody))
	qp.Close()

	writer.Close()
	return c.smtpSend(ctx, buf.Bytes(), msg)
}

func (c *Client) smtpSend(ctx context.Context, data []byte, msg *Message) error {
	dialer := net.Dialer{Timeout: c.cfg.Timeout}
	conn, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", c.cfg.Host, c.cfg.Port))
	if err != nil {
		return err
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	if c.cfg.TLS != nil {
		client.StartTLS(c.cfg.TLS)
	}
	auth := smtp.PlainAuth("", c.cfg.Username, c.cfg.Password, c.cfg.Host)
	client.Auth(auth)
	client.Mail(c.cfg.From)
	for _, r := range msg.To {
		client.Rcpt(r)
	}
	w, _ := client.Data()
	w.Write(data)
	return w.Close()
}
