package orchestrator

import (
	"fmt"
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
	serverIp     string
	serverPort   string
}

func (orchestrator *Orchestrator) InitLoop() {
	listener, err := net.Listen("tcp", orchestrator.proxyPort)
	if err != nil {
		return fmt.Errorf("client connection could not be established: %w", err)
	}

	go func(){
		for{
			clientConn, err := listener.Accept()
			if err != nil{
				
			}
			go orchestrator.Connect()
		}
	}()
}

func (orchestrator *Orchestrator) Connet(proxyServer net.Conn) error {
	serverConn, err := net.Dial("tcp", serverAddress)
	if err != nil {
		return fmt.Errorf("server connection could not be established: %w", err)
	}

	tunnel.ConnectionHandler(clientConn, serverConn)
}

func (orchestrator *Orchestrator) A 
