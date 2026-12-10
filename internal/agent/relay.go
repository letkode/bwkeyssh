package agent

import (
	"errors"
	"io"
	"io/fs"
	"net"
)

// Relay copies in to the agent connection and the answers to out until either
// side ends, and closes conn.
func Relay(conn net.Conn, in io.Reader, out io.Writer) error {
	done := make(chan error, 2)
	go func() {
		_, err := io.Copy(conn, in)
		done <- err
	}()
	go func() {
		_, err := io.Copy(out, conn)
		done <- err
	}()
	// The other copy may stay blocked reading in; the process ends with it.
	err := <-done
	_ = conn.Close()
	if errors.Is(err, net.ErrClosed) || errors.Is(err, fs.ErrClosed) || errors.Is(err, io.ErrClosedPipe) {
		return nil
	}
	return err
}
