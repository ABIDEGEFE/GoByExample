package httpclient

import (
	"fmt"
	"strings"
)

func CheckCache(hostname string)string{
	fmt.Println("I am checking cache", hostname)
	if strings.EqualFold("localhost", hostname){
		return "123.33.33.33"
	}
	return ""
}