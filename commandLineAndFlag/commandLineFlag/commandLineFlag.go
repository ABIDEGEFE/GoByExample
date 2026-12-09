package commandLineFlag

import (
	"fmt"
	"flag"
)

func GoCommandLineFlag(){
	fmt.Println("Go command line flag is running")
}

func CommandLineFlagCaller(){
	wrdPtr := flag.String("word", "foo", "It is string")
	numPtr := flag.Int("numb", 43, "It is a number")
	fork := flag.Bool("fork", false, "It is boolean")
	var svar string
	flag.StringVar(&svar, "svar", "bar", "It is defined string variable")

	flag.Parse()

	fmt.Println("Word: ", *wrdPtr)
	fmt.Println("Number: ", *numPtr)
	fmt.Println("Fork: ", *fork)
	fmt.Println("Svar: ", svar)
	fmt.Println("Args: ", flag.Args())
}