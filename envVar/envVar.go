package envVar


import (
	"fmt"
	"os"
)

func GoEnvVar(){
	fmt.Println("Go env var is running.")
}

func EnvVarCaller(){
   os.Setenv("FOO", "1") // setting environmental variable which would be accessed from the environment.
   fmt.Println(os.Getenv("HOME")) // Although we could not delclare 'HOME' in this program it could be accessed from else where once It is defined as envrionmental variable.
   fmt.Println(os.Getenv("FOO")) // Getting a value of the variable using its key

   for _, e := range os.Environ(){
	fmt.Println(e)
   }

   // Enviromental variables could be store in different files based on their purpose.
   // In linux operating system, they might be found in ~/.bashrc, ~/.profile, /etc/environment...
}