package writingFile

import (
	"fmt"
	"os"
	"path/filepath"
	"bufio"

)

func GoWritingFile(){
	fmt.Println("Go file writing is running..")
}

func check(e error){
	if e != nil{
		panic(e)
	}
}
func WritingFileCaller(){
   d1 := []byte("go is there\nWhere is you")
   path1 := filepath.Join(os.TempDir(), "dat1")
   /*
   os.WriteFile(path, data, mode): Writes a complete slice of bytes ([]byte) to a file in one single call. 
   It automatically creates the file if it doesn't exist, overwrites it if it does, writes the data, sets the file permissions (mode, e.g., 0644), and closes the file. 
   Use this when you have all your data ready in memory and want the simplest way to save it.
   */
   err := os.WriteFile(path1, d1, 0644)
   check(err)

   path2 := filepath.Join(os.TempDir(), "dat2")
   /*
   Creates or truncates (empties) a file at the given path and opens it for reading and writing. 
   It returns a file handle (*os.File) and an error. 
   Unlike os.WriteFile, this leaves the file open, so you must remember to call defer f.Close() afterward.
   */
   f, err := os.Create(path2)
   defer f.Close()
   check(err)
   fmt.Println(f)

   d2 := []byte{112, 112, 113,110, 120}
   /*
   Writes raw bytes ([]byte) directly to the open file. 
   Every time you call this, your program makes a system call to the operating system to write those bytes.
   */
   n2, err := f.Write(d2)
   check(err)
   fmt.Printf("%d bytes wrote\n", n2)

   n3, err := f.WriteString("I am using writing string\n")
   fmt.Printf("%d bytes wrote\n", n3)
   /*
   Forces the operating system to flush its internal memory caches and physically write the data to the hard drive/SSD. 
   Normally, the OS delays writing to disk to improve speed; Sync() guarantees the data is safely saved on physical hardware before your code moves on (crucial for databases or critical logs).
   */
   f.Sync()

   /*
   Making thousands of small f.Write() calls is slow because each call talks directly to the operating system.
   The bufio package solves this by collecting data in your program's memory first.
   */
   w := bufio.NewWriter(f)
   n4, err := w.WriteString("I have written buffered data\n")
   check(err)
   fmt.Printf("%d byte wrote\n", n4)
   /*
   Forces any remaining data sitting in the memory buffer to be written to the underlying file (f).
   */
   w.Flush()
}