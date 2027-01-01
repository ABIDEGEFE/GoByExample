package httpclient

import (
	"fmt"
	// "bufio"
	"net/http"
   "codingPractice/network"
   // "time"
   "encoding/json"
)

func GoHttpclient(){
	fmt.Println("Go http client is running")
}

func HttpclientCaller(){
   // resp, err := http.Get("https://gobyexample.com")
   // if err != nil{
	// panic(err)
   // }
   // // Closes a stream (io.ReadCloser) tied to an HTTP response so sockets/resources aren't leaked.
   // defer resp.Body.Close()
   // fmt.Println("Status", resp.Status, "\n")

   // scanner := bufio.NewScanner(resp.Body)
   // for i := 0; scanner.Scan() && i < 50; i++{
	// fmt.Println(scanner.Text())
   // }

   // if err := scanner.Err(); err != nil{
	// panic(err)
   // }
   url := "http://localhost"
   scheme, hostname := ParseUrl(url)
   fmt.Println("Scheme", scheme, "hostname", hostname)
   
   ipaddr := CheckCache(hostname)
   if ipaddr == ""{
      // tcphandshake := network.Network(ipaddr)
      ipaddr = DnsServer(hostname)
   }

   tcphandshake := network.Network(ipaddr)
   if tcphandshake{
      fmt.Println("TCP handshake succeded. Start communication with the server")
      targetURL := fmt.Sprintf("%s://%s:8090/hello", scheme, hostname)
      resp, err := http.Get(targetURL)
      if err != nil{
         fmt.Println("Error:", err)
      }
      defer resp.Body.Close()
      var result map[string]string
      if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
         fmt.Println("Decode error:", err)
         return
	   }

	   fmt.Println("Server sent:", result["message"]) 
   }else{
      fmt.Println("TCP handshake failed.")
   }
   // time.Sleep(time.Second)
}