package tempContent

import (
	"fmt"
	"os"
	"path/filepath"
)

func GoTempContent(){
	fmt.Println("Go temp content is running.")
}

func check(e error){
	if e != nil{
		panic(e)
	}
}

func TempContentCaller(){
   f, err := os.CreateTemp("", "sampleTemp") // create temporary file which would be removed after the program exits.
   check(err)
   fmt.Println(f)
   defer os.Remove(f.Name())

   dname, err := os.MkdirTemp("", "tempDir") // create temporary directory which would be removed after the program exits.
   check(err)
   fmt.Println(dname)
   defer os.RemoveAll(dname)

   fname := filepath.Join(dname, "file1")
   err = os.WriteFile(fname, []byte{1, 2, 4}, 0666)
   check(err)
   fmt.Println("content written to ", fname)
}