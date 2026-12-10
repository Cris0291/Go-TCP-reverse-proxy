package tunnel

import (
	"errors"
	"io"
	"net"
	"sync"
)

func ConnectionHandler(client net.Conn, server net.Conn) error {
	defer client.Close()
	defer server.Close()

	var err1 error
	var err2 error

	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()

		_, err1 = io.Copy(server, client)

		if err1 != nil {
			client.Close()
			server.Close()
			return
		}

		tcpConn, ok := server.(*net.TCPConn)

		if ok {
			tcpConn.CloseWrite()
		}
	}()

	go func() {
		defer wg.Done()

		_, err2 = io.Copy(client, server)

		if err2 != nil {
			client.Close()
			server.Close()
			return
		}

		tcpConn, ok := client.(*net.TCPConn)

		if ok {
			tcpConn.CloseWrite()
		}
	}()

	wg.Wait()

	if err1 != nil && !errors.Is(err1, net.ErrClosed) {
		return err1
	}

	if err2 != nil && !errors.Is(err2, net.ErrClosed) {
		return err2
	}

	return nil
}
