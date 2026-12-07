package embedDirective

import (
	"fmt"
	"embed"
)
/*
The //go:embed directive bundles static files directly into compiled Go binary at build time, 
removing the need to deploy those files separately to production server.
*/
func GoEmbedDirective(){
	fmt.Println("Go embed directive is running.")
}

/*
At runtime, the program accesses the data directly from memory as a string, []byte, or a virtual read-only filesystem (embed.FS). 
You cannot modify, delete, or write to these embedded files while the program is running.
*/

//go:embed folder/single_file.txt
var fileString string

//go:embed folder/single_file.txt
var fileByte []byte

//go:embed folder/single_file.txt
//go:embed folder/file1.hash
//go:embed folder/file2.hash
var folder embed.FS


// build the program: 'go build -o bin/myserver ./app/main.go
// Delete file1.hash and file2.hash
// Then execute the built binary using './bin/myserver'. The content of all files should be displayled although we deleted some of them
// Contents will be bundled into the binary permanently, and updating their content even require re-build and re-deploy
func EmbedDirectiveCaller() {

    print(fileString)
    print(string(fileByte))

    fmt.Println(folder)
    content1, _ := folder.ReadFile("folder/file1.hash")
    print(string(content1))

    content2, _ := folder.ReadFile("folder/file2.hash")
    print(string(content2))
}