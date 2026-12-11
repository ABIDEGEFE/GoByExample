package httpclient

import (
	"fmt"
	"bufio"
	"net/http"
)

func GoHttpclient(){
	fmt.Println("Go http client is running")
}

func HttpclientCaller(){
   resp, err := http.Get("https://gobyexample.com")
   if err != nil{
	panic(err)
   }
   // Closes a stream (io.ReadCloser) tied to an HTTP response so sockets/resources aren't leaked.
   defer resp.Body.Close()
   fmt.Println("Status", resp.Status, "\n")

   scanner := bufio.NewScanner(resp.Body)
   for i := 0; scanner.Scan() && i < 50; i++{
	fmt.Println(scanner.Text())
   }

   if err := scanner.Err(); err != nil{
	panic(err)
   }
}