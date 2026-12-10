//go:build !windows

package agent

import (
	"context"
	"net"
)

// Dial connects to an agent at addr, a Unix socket.
func Dial(ctx context.Context, addr string) (net.Conn, error) { return dialUnix(ctx, addr) }
