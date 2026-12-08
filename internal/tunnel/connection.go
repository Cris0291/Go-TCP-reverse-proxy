package tunnel

import (
	"io"
	"net"
	"sync"
)

type ConnectionType int

const (
	ClientConnection ConnectionType = 0
	ServerConnection ConnectionType = 1
)

func ConnectionHandler(client net.Conn, server net.Conn) error {
	errCh1 := make(chan error)
	errCh2 := make(chan error)
	var err error

	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()

		_, err := io.Copy(server, client)
		if err != nil {
			errCh1 <- err
		}

		tcpConn, ok := server.(*net.TCPConn)

		if ok {
			tcpConn.CloseWrite()
		}
	}()

	go func() {
		defer wg.Done()

		_, err := io.Copy(client, server)
		if err != nil {
			errCh2 <- err
		}

		tcpConn, ok := client.(*net.TCPConn)

		if ok {
			tcpConn.CloseWrite()
		}
	}()

	select {
	case err = <-errCh1:
		client.Close()
		server.Close()
	case err = <-errCh2:
		client.Close()
		server.Close()
	}

	wg.Wait()

	return err
}
