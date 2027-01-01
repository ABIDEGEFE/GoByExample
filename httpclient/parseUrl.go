package httpclient

import (
	"fmt"
	"log"
	"net/url"
)

func ParseUrl(rawUrl string) (string, string){
	fmt.Println("I am parsing url")
	parsedUrl, err := url.Parse(rawUrl)
	if err != nil{
		log.Fatal(err)
	}
	scheme := parsedUrl.Scheme
	hostname := parsedUrl.Hostname()
	fmt.Println("URL Parsed. Check hostname in cache for", rawUrl, "Scheme:", scheme, "Hostname:", hostname)
	
	return scheme, hostname
}