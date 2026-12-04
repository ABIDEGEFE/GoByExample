package lineFilter

import (
	"fmt"
	"os"
	"bufio"
	// "strings"
	"regexp"
)

func GoLineFilter(){
	fmt.Println("Go line filter is running.")
}
// A line filter is useful because it does not need to load the whole log into memory: it can process a huge file one line at a time
func LineFilterCaller(){

	// scanner := bufio.NewScanner(os.Stdin)
	// for scanner.Scan(){
	// 	ucl := strings.ToUpper(scanner.Text())
	// 	fmt.Println(ucl)
	// }
	// if err := scanner.Err(); err != nil{
	// 	fmt.Fprintln(os.Stderr, "Error:", err)
	// 	os.Exit(1)
	// }
	ExtractErrorLogs()
}
// ========================= SCENARIO: ASSUMING A LOG FILE AND A LINE FILTER WHICH EXTRACTS COMPLEX ERROR CONTAINING LINES ============
func ExtractErrorLogs(){
	r := regexp.MustCompile(".*ERROR.*")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan(){
		// fmt.Println(scanner.Text())
		errorLog := r.FindString(scanner.Text())
		fmt.Println(errorLog)
	}
	if err := scanner.Err(); err != nil{
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}