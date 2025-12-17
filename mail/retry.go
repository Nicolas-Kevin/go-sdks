// SPDX-License-Identifier: MIT
package mail

import (
	"context"
	"time"
)

func (c *Client) sendWithRetry(ctx context.Context, msg *Message) error {
	var err error
	for i := 0; i < c.retry; i++ {
		err = c.Send(ctx, msg)
		if err == nil {
			return nil
		}
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	return err
}
