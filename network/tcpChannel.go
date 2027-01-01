package network

var HandshakeR = make(chan string)
var HandshakeS = make(chan string, 2)