// SPDX-License-Identifier: MIT
package mail

import (
	"crypto/tls"
	"time"
)

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	Timeout  time.Duration
	TLS      *tls.Config
}
