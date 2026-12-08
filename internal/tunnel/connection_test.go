package tunnel_test

import (
	"io"
	"net"
	"testing"

	"github.com/Cris0291/myproxy/internal/tunnel"
)

func TestConnectionHandler(t *testing.T) {
	// Arrange
	test := "Hello World"

	testClient, proxy_server, err := createConnectionPair()
	if err != nil {
		t.Fatalf("client-proxy connection could not be established returned an error: %v", err)
	}

	testServer, proxy_client, err := createConnectionPair()
	if err != nil {
		t.Fatalf("proxy-server connection could not be established returned an error: %v", err)
	}

	// Act
	_, err = testClient.Write([]byte(test))
	if err != nil {
		t.Fatalf("client could not write data returned an error: %v", err)
	}
	tcpConn, ok := testClient.(*net.TCPConn)
	if ok {
		tcpConn.CloseWrite()
	}

	go func() {
		buf, err := io.ReadAll(testServer)
		if err != nil {
			t.Errorf("test server could not read message returned an error: %v", err)
			return
		}

		_, err = testServer.Write(buf)
		if err != nil {
			t.Errorf("test server could not read message returned an error: %v", err)
			return
		}
		tcpConn, ok := testServer.(*net.TCPConn)
		if ok {
			tcpConn.CloseWrite()
		}
	}()

	err = tunnel.ConnectionHandler(proxy_server, proxy_client)

	data, err := io.ReadAll(test_client)
	if err != nil {
		t.Fatalf("client read returned an error: %v", err)
	}
	res := string(data)

	// Assert
	for {
		select {
		case err := <-errCh1:
			t.Fatalf("proxy server-client returned an error: %v", err)
		case err := <-errCh2:
			t.Fatalf("proxy client-server returned an error: %v", err)
		case <-done:
			select {
			case err := <-errCh1:
				t.Fatalf("proxy server-client after done returned an error: %v", err)
			case err := <-errCh2:
				t.Fatalf("proxy cleint-server after done returned an error: %v", err)
			default:
				if res != test {
					t.Fatalf("test failed waht client read is not the same that it sent")
				}
			}
		}
	}
}

func createConnectionPair() (net.Conn, net.Conn, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}

	clientConn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		return nil, nil, err
	}

	serverConn, err := listener.Accept()
	if err != nil {
		return nil, nil, err
	}

	return clientConn, serverConn, nil
}
