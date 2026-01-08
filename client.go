package opsocket

import (
	"context"
	"sync"
)

type ConnCtxKeyType string

const ConnCtxKey ConnCtxKeyType = "akjsdlkanabj"

type Client struct {
	ID        string
	IsAlive   bool
	Ctx       context.Context
	Cancel    context.CancelFunc
	writeLock sync.Mutex
}
