package tunnel_test

import (
	"errors"
	"io"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/Cris0291/myproxy/internal/tunnel"
)

func TestHalfClosed(t *testing.T) {
	// Arrange
	test := "Hello World"

	testClient, proxyServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("client-proxy connection could not be established returned an error: %v", err)
	}

	proxyClient, testServer, err := createConnectionPair()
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
			t.Errorf("test server could not write message returned an error: %v", err)
			return
		}
		tcpConn, ok := testServer.(*net.TCPConn)
		if ok {
			tcpConn.CloseWrite()
		}
	}()

	err = tunnel.ConnectionHandler(proxyServer, proxyClient)
	if err != nil {
		t.Errorf("there was a problem with tunnel connections returned an error: %v", err)
	}

	data, err := io.ReadAll(testClient)
	if err != nil {
		t.Fatalf("client read returned an error: %v", err)
	}
	res := string(data)

	// Assert
	if res != test {
		t.Errorf("res %q, test %q", res, test)
	}

	_, err = io.ReadAll(proxyClient)
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("proxy client was not closed corretly returned an error: %v", err)
	}

	_, err = io.ReadAll(proxyServer)
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("proxy server was not closed correctly returned an error: %v", err)
	}
}

func TestReset(t *testing.T) {
	// Arrange
	resChannel := make(chan error, 1)
	var resErr error
	test := "Hello World"
	payload := make([]byte, len(test))

	testClient, proxyServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("client-proxy connection could not be established returned an error: %v", err)
	}

	proxyClient, testServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("proxy-server connection could not be established returned an error: %v", err)
	}

	go func() {
		resErr = tunnel.ConnectionHandler(proxyServer, proxyClient)
		resChannel <- resErr
	}()

	// Act
	_, err = testClient.Write([]byte(test))
	if err != nil {
		t.Fatalf("client could not write data returned an error: %v", err)
	}

	go func() {
		_, err := io.ReadFull(testServer, payload)
		if err != nil {
			t.Errorf("test server could not read message returned an error: %v", err)
			return
		}
		tcpConn, ok := testServer.(*net.TCPConn)
		if !ok {
			t.Errorf("net.Conn implementation is not net.TcpConn")
			return
		}
		tcpConn.SetLinger(0)
		tcpConn.Close()
	}()

	// Assert
	select {
	case err := <-resChannel:
		if err == nil || !errors.Is(err, syscall.ECONNRESET) {
			t.Errorf("proxy tunnel did not return correct error returned an error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("handler did not returned")
	}
}

func Test1MBHalfClosed(t *testing.T) {
	// Arrange
	test := createLargeString(2000)
	chanErr := make(chan error)

	testClient, proxyServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("client-proxy connection could not be established returned an error: %v", err)
	}

	proxyClient, testServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("proxy-server connection could not be established returned an error: %v", err)
	}

	go func() {
		err = tunnel.ConnectionHandler(proxyServer, proxyClient)
		chanErr <- err
	}()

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
			t.Errorf("test server could not write message returned an error: %v", err)
			return
		}
		tcpConn, ok := testServer.(*net.TCPConn)
		if !ok {
			t.Errorf("net.Conn implementation is not net.TcpConn")
			return
		}
		tcpConn.CloseWrite()
	}()

	data, err := io.ReadAll(testClient)
	if err != nil {
		t.Fatalf("client read returned an error: %v", err)
	}
	res := string(data)

	// Assert
	if res != test {
		t.Errorf("res %q, test %q", res, test)
	}

	_, err = io.ReadAll(proxyClient)
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("proxy client was not closed corretly returned an error: %v", err)
	}

	_, err = io.ReadAll(proxyServer)
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("proxy server was not closed correctly returned an error: %v", err)
	}
}

func TestEcho(t *testing.T) {
	// Arrange
	size := 2000
	test := createLargeString(size)
	chanErr := make(chan error)

	testClient, proxyServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("client-proxy connection could not be established returned an error: %v", err)
	}

	proxyClient, testServer, err := createConnectionPair()
	if err != nil {
		t.Fatalf("proxy-server connection could not be established returned an error: %v", err)
	}

	go func() {
		err = tunnel.ConnectionHandler(proxyServer, proxyClient)
		chanErr <- err
	}()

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
		_, err := io.Copy(testServer, testServer)
		if err != nil {
			t.Errorf("test server could not read message returned an error: %v", err)
			return
		}

		tcpConn, ok := testServer.(*net.TCPConn)
		if !ok {
			t.Errorf("net.Conn implementation is not net.TcpConn")
			return
		}
		tcpConn.CloseWrite()
	}()

	data, err := io.ReadAll(testClient)
	if err != nil {
		t.Fatalf("client read returned an error: %v", err)
	}
	res := string(data)

	// Assert
	if res != test {
		t.Errorf("res %q, test %q", res, test)
	}

	_, err = io.ReadAll(proxyClient)
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("proxy client was not closed corretly returned an error: %v", err)
	}

	_, err = io.ReadAll(proxyServer)
	if !errors.Is(err, net.ErrClosed) {
		t.Errorf("proxy server was not closed correctly returned an error: %v", err)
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

func createLargeString(size int) string {
	var res string
	for range size {
		res += "a"
	}

	return res
}
