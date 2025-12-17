// SPDX-License-Identifier: MIT
package mail

import "context"

func (c *Client) startWorkers() {
	for i := 0; i < c.workers; i++ {
		go func() {
			for msg := range c.queue {
				_ = c.sendWithRetry(context.Background(), msg)
			}
		}()
	}
}

func (c *Client) SendAsync(msg *Message) {
	select {
	case c.queue <- msg:
	default:
	}
}
