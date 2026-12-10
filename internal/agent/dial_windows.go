package agent

import (
	"context"
	"net"
	"strings"

	"github.com/Microsoft/go-winio"
)

// Dial connects to an agent at addr: a named pipe or a Unix socket.
func Dial(ctx context.Context, addr string) (net.Conn, error) {
	if strings.HasPrefix(addr, `\\.\pipe\`) {
		return winio.DialPipeContext(ctx, addr)
	}
	return dialUnix(ctx, addr)
}
