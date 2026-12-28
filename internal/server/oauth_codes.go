package server

import (
	"sync"
	"time"
)

const codeLife = 2 * time.Minute

// authCode is an approval waiting to be exchanged for tokens. password is the
// hash in force when it was given: changing the password voids it.
type authCode struct {
	client, redirect, challenge, name, password string
	until                                       time.Time
}

// authCodes holds them in memory: they live for minutes, and only someone who
// typed the password can add one.
type authCodes struct {
	mu   sync.Mutex
	byID map[string]authCode
}

func newAuthCodes() *authCodes { return &authCodes{byID: map[string]authCode{}} }

func (c *authCodes) add(hash []byte, a authCode) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for k, v := range c.byID {
		if now.After(v.until) {
			delete(c.byID, k)
		}
	}
	a.until = now.Add(codeLife)
	c.byID[string(hash)] = a
}

// take returns a code once.
func (c *authCodes) take(hash []byte) (authCode, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	a, ok := c.byID[string(hash)]
	delete(c.byID, string(hash))
	return a, ok && time.Now().Before(a.until)
}
