package commandLineArgument

import (
	"fmt"
	"os"
)

func GoCommandLineArgument(){
	fmt.Println("Go command line argument is running.")
}

func CommandLineArgumentCaller(){

    argsWithProg := os.Args
    argsWithoutProg := os.Args[1:]

    arg := os.Args[3]
    arg2 := os.Args[2]

    fmt.Println("Sum: ", arg+arg2)
    fmt.Println(argsWithProg)
    fmt.Println(argsWithoutProg)
    fmt.Println(arg)
}

