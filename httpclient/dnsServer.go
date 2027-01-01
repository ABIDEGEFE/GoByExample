package httpclient

import (
	"fmt"
	"strings"
)

func DnsServer(hostname string) string{
	fmt.Println("I am dns server")
	if strings.EqualFold(hostname, "hostname"){
		return "123.33.33.33"
	}
	return ""
}

