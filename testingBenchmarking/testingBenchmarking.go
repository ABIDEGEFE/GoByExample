package testingBenchmarking

import (
	"fmt"
)

func GoTestingBenchmarking(){
	fmt.Println("Go testing and benchmarking is running.")
}

func IntMin(a, b int)int{
	if a < b{
		return a
	}
	return b
}

