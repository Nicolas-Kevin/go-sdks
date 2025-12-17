// SPDX-License-Identifier: MIT
package mail

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Message struct {
	To       []string
	Subject  string
	TextBody string
	HTMLBody string
}

var alertCache = map[string]time.Time{}

func (c *Client) Notify(ctx context.Context, to []string, subject, body string) {
	c.SendAsync(&Message{To: to, Subject: subject, TextBody: body})
}

func (c *Client) Alert(ctx context.Context, level, title, content string, to []string) error {
	key := level + ":" + title
	if t, ok := alertCache[key]; ok && time.Since(t) < 5*time.Minute {
		return nil
	}
	alertCache[key] = time.Now()

	subject := fmt.Sprintf("[ALERT][%s] %s", strings.ToUpper(level), title)
	return c.sendWithRetry(ctx, &Message{To: to, Subject: subject, TextBody: content})
}
