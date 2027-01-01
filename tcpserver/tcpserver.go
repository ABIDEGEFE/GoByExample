package tcpserver

import (
	"fmt"
	"log"
	"net"
	"bufio"
	"strings"
)

func GoTCPServer(){
	fmt.Println("Go TCP server is running..")
}

func TCPServerCaller(){
	listner, err := net.Listen("tcp", ":8090") // starting the server process and attach specific port to listen incoming requests.
	if err != nil{
       log.Fatal("Error listening", err)
	}
	defer listner.Close()

	for {
		conn, err := listner.Accept() // accept the request and return the active connection
		if err != nil{
			log.Fatal("Error accepting connection", err)
			continue
		}
		go handleConnection(conn) // launch a thread to handle the current active connection
	}
}

func handleConnection(conn net.Conn){
    defer conn.Close()
	reader := bufio.NewReader(conn)  // read raw bytes from the connection
	message, err := reader.ReadString('\n') // change the raw byte to human-readable strings
	if err != nil {
		log.Fatal("Read error", err)
		return
	}

	ackMsg := strings.ToUpper(strings.TrimSpace(message))
	response := fmt.Sprintf("ACK: %s\n", ackMsg)
    _, err = conn.Write([]byte(response)) // write back the response to the client through the created active connection.
    if err != nil{
		log.Fatal("Error writing a response", err)
	}
}