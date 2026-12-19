package orchestrator

import (
	"errors"
	"net"

	tunnel "github.com/Cris0291/myproxy/internal/tunnel"
)

type ConnectionType int

const (
	ClientConnection ConnectionType = 0
	ServerConnection ConnectionType = 1
)

type ConnectionDirection int

const (
	ReadDirection  ConnectionDirection = 0
	WriteDirection ConnectionDirection = 1
)

type PairConn struct {
	Client net.Conn
	Server net.Conn
}

type Orchestrator struct {
	serverIP   string
	serverPort string
}

func (orchestrator *Orchestrator) AcceptConnections(listener net.Listener) error {
	for {
		proxyServer, err := listener.Accept()
		if err != nil && !errors.Is(err, net.ErrClosed) {
			return err
		} else if err != nil && errors.Is(err, net.ErrClosed) {
			return nil
		}

		go orchestrator.Connect(proxyServer)
	}
}

func (orchestrator *Orchestrator) Connect(proxyServer net.Conn) {
	proxyClient, err := net.Dial("tcp", orchestrator.serverIP)
	if err != nil {
		orchestrator.CloseConnectionOnFailureHelper(proxyClient)
	}

	tunnel.ConnectionHandler(proxyServer, proxyClient)
}

func (orchestrator *Orchestrator) CloseConnectionOnFailureHelper(conn net.Conn) {
	tcpConn, ok := conn.(*net.TCPConn)
	if ok {
		tcpConn.SetLinger(0)
		tcpConn.Close()
	} else {
		conn.Close()
		// log somewhere
	}
}
