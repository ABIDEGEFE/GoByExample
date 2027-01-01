package network

import (
	"fmt"
	"codingPractice/httpserver"
)

func Network(ipaddress string)bool{
	fmt.Println("I am network")
	fmt.Println("I am searching for the gateway to the internet to access", ipaddress)
	go httpserver.ServerTcpHandShake(HandshakeR, HandshakeS)
	return TCP()
}