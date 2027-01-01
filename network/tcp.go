package network

import (
	"fmt"
)

func TCP()bool{
	fmt.Println("I am tcp")
    handshakeS := HandshakeS
	handshakeR := HandshakeR
	
	handshakeS <- "SYN"
	fmt.Println("I sent it")
	for hd := range handshakeR{
      
	  if hd == "SYN + ACK"{
		fmt.Println("Client round2:", hd)
		handshakeS <- "ACK"
		return true
	  }
	}

	return false
}