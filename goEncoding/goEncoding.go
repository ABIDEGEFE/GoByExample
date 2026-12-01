package goEncoding

import (
	"fmt"
	b64 "encoding/base64"
	"strings"
)

func GoEncoding(){
	fmt.Println("Go encoding is running.")
}

func EncodingCaller(){
	data := "ab9843'a fjdk%^8alf]ak34$#'afd"
	sEnc := b64.StdEncoding.EncodeToString([]byte(data))
	fmt.Println("Encoded to:", sEnc)

	dEnc, _ := b64.StdEncoding.DecodeString(sEnc)
	fmt.Println("Decoded to:", string(dEnc))

	uEnc := b64.URLEncoding.EncodeToString([]byte(data))
	fmt.Println("URL encoding:", uEnc)

	SenderSystem()
}

// =============================== SCENARIO: ASSUMING SENDING DATA THROUGH OLD SYSTEM WHICH DOES NOT SUPPORT SPECIAL CHARACTERS =================
// encoding helps the network to have the same supported data format which is mainly plain text.

// Assume this is the sender system which is encoding the data and sending to the reciever through a ceratin old system
func SenderSystem(){
   data := "abcd#efg"
   dataEnc := b64.StdEncoding.EncodeToString([]byte(data))
   MediatorOldSystem(dataEnc)
}

// Assume this is the old system which is a brigde between the sender and the reciever but could not support special characters
func MediatorOldSystem(data string){
   if strings.Contains(data, "#"){
	fmt.Println("Unsupported file")
	return // If the sender did not encode the orginal data this system will return here and never transfer the data to the reciever
   }
   RecieverSystem(data)
}

// Assume this is the reciever system which recieve and decode the original data
func RecieverSystem(data string){
   dataDec, _ := b64.StdEncoding.DecodeString(data)
   fmt.Println("I have recieved the data.", string(dataDec))
}