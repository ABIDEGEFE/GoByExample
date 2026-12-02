package readingFile


import (
	"fmt"
	"os"
	"path/filepath"
	"io"
	"bufio"
)

func GoReadingFile(){
	fmt.Println("Go reading file is running.")
}

func check(e error){
	if e != nil{
		panic(e)
	}
}
func ReadingFileCaller(){
   path := filepath.Join(os.TempDir(), "dat")
   dat, err := os.ReadFile(path)  // Read all byte at once from disk
   check(err)
   fmt.Printf("Data: %s\n", dat)

   f, err := os.Open(path) // Ask the operating system to hand in file handler in read-only mode
   check(err)
   b1 := make([]byte, 5) // Creating pre-sized container to pour specified bytes into from disk
   n1, err := f.Read(b1) // pour specifed byte in b1 starting from the current cursor. n1 is the actuall number of byte read
   check(err)
   fmt.Printf("Read byte %d with data: %s\n", n1, b1) // change the byte to string to get the actual string data. And the cursor now moves to index 6

   o2, err := f.Seek(6, io.SeekStart)  // move the cursor 6 byte forward starting from index 0
   check(err)
   b2 := make([]byte, 2) // pre-sized container to pour the read byte into
   n2, err := f.Read(b2) // pour the specifed bytes into the pre-sized container
   check(err)
   fmt.Printf("%d bytes @ %d with data: %s\n", n2, o2, b2) // the cursor is at index 8 at this point

   o3, err := f.Seek(4, io.SeekCurrent) // putt the cursor 4 bytes forward starting from the current position of the index which is 8
   check(err)  
   b3 := make([]byte, 4) //pre-sized container to pour specified byte into from the disk
   n3, err := f.Read(b3)  // pour the specified byte respect to the index into b3
   check(err)  
   fmt.Printf("%d bytes at %d with data: %s\n", n3, o3, b3) // the cursor is now at index 12

   o4, err := f.Seek(6, io.SeekStart) // putting the cursor 6 bytes forward from index 0
   check(err)  
   b4 := make([]byte, 4) // pre-sized container to pour the specified byte into
   n4, err := io.ReadAtLeast(f, b4, 4) // ReadAtLeast gurantees the minimum byte read. While f.Read may fail during reading bytes and return small amount of bytes than expected
   check(err)  
   fmt.Printf("%d bytes read at %d with data: %s\n", n4, o4, b4)

   _, err = f.Seek(0, io.SeekStart) // putting the cursor back to index 0
   check(err)
   r4 := bufio.NewReader(f) // This enchance read time by reading specified bytes at once from disk and put in RAM instead of reading byte after byte from disk like f.Read does.
   b4, err = r4.Peek(5)
   check(err)
   fmt.Printf("5 bytes read with data: %s\n", b4)
}