package httpserver

import (
	"fmt"
)

func ServerTcpHandShake(handshakeR chan string, handshakeS chan string){
	// handshakeR := network.HandshakeR
	// handshakeS := network.HandshakeS

    for hd := range handshakeS{
       if hd == "SYN"{
		fmt.Println("first round:", hd)
		handshakeR <- "SYN + ACK"
	   }else if hd == "ACK"{
		fmt.Println("second round:", hd)
		HttpserverCaller(true)
	   }
	}
	HttpserverCaller(false)
}