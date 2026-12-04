package goFilepath

import (
	"fmt"
	"path/filepath"
	"strings"
)

func GoFilePath(){
	fmt.Println("Go file path is running")
}

func FilePathCaller(){
	p := filepath.Join("dir1", "dir2", "dir3", "filename") 
	fmt.Println(p)
	fmt.Println(filepath.Join("a///c", "///", "b", "d")) // Join normalise file path in addition to make file path portable

	fmt.Println("directory:", filepath.Dir(p))  // returns only directories
	fmt.Println("File name:", filepath.Base(p)) // returns only files

	fmt.Println(filepath.IsAbs("/a/b/c")) // returns true if the path is absolute else returns false

	fmt.Println(filepath.Ext("package.json"))  // returns the extension of the file
	fmt.Println(strings.TrimSuffix("package.json", filepath.Ext("package.json"))) // returns a file without extension

	fmt.Println(filepath.Rel("a/b", "a/k/d/a/b/f")) // returns a relative path which could be reached from the base path
}