package httpserver

import (
	"fmt"
	"net/http"
	"os"
	"encoding/json"
)

func GoHttpserver(){
	fmt.Println("Go http server is running")
}

func HttpServerCallerStart(){
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/headers", headers)
	fmt.Println("Server starts on: 8090")
	http.ListenAndServe(":8090", nil)
}

func HttpserverCaller(tcpSucceded bool){
//    tcpSucceded := ServerTcpHandShake()
   if tcpSucceded{
	fmt.Println("TCP handshake succeded!!")
	// os.Exit(1)
	// http.HandleFunc("/hello", hello)
	// http.HandleFunc("/headers", headers)
	// http.ListenAndServe(":8090", nil)
   }else{
	fmt.Println("TCP handshake failed.")
	os.Exit(1)
   }

}

func hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	msg := map[string]string{"message": "Hey there"}
	json.NewEncoder(w).Encode(msg)
}

func headers(w http.ResponseWriter, r *http.Request){
	for header, name  := range r.Header{
		for _, h := range header{
			fmt.Fprintf(w, "%v: %v\n", name, h)
		}
	}
}