package directories

import (
	"fmt"
	"os"
	"io/fs"
	"path/filepath"
)

func GoDirectory(){
	fmt.Println("Go directory is running")
}

func check(e error){
	if e != nil{
		panic(e)
	}
}
func DirectoryCaller(){
   err := os.Mkdir("subdir", 0755)  // creaet a directory with access mode 0755
   check(err)
   defer os.RemoveAll("subdir")  // remove the directory and its childs when the function exit

   createEmptyFile := func(name string){
	d := []byte("")
	check(os.WriteFile(name, d, 0644))
   }
   createEmptyFile("subdir/file1")

   err = os.MkdirAll("subdir/parent/child", 0755) // create directory and its sub directories
   check(err)

   createEmptyFile("subdir/parent/file1")
   createEmptyFile("subdir/parent/file2")
   createEmptyFile("subdir/parent/child/file3")

   c, err := os.ReadDir("subdir/parent") // returns list of contents of the directory
   check(err)
  
   for _, entry := range c{
	fmt.Println(" ", entry.Name(), entry.IsDir())
   }

   err = os.Chdir("subdir/parent/child") // change the current directory to the specified one
   check(err)
  
   fmt.Println("Contents of subdir")
   c, err = os.ReadDir(".")
   for _, entry := range c{
	fmt.Println(" ", entry.Name(), entry.IsDir())
   }

   err = os.Chdir("../../..")
   check(err)
   fmt.Println("Visiting sub directories")
   err = filepath.WalkDir("subdir", visit) // visit all parent and child directories and files recursively
   check(err)
}

func visit(path string, d fs.DirEntry, err error)error{
	if err != nil{
		return err
	}
	fmt.Println(" ", path, d.IsDir())
	return nil
}