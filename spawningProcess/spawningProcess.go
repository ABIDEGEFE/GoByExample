package spawningProcess

import (
	"errors"
	"fmt"
	"os/exec"
	"io"
)

func GoSpawningProcess(){
	fmt.Println("Go spawning process is running..")
}

// Our brain should click to spawn an external process (os/exec) whenever the work is best done by an existing, standalone program rather than Go code.
// Launching a spawning process is relatively heavy when we compare with lightweight goroutines.
// We should use it when we think about interacting with external tools, OS level tasks and running untrusted code which might be scripts written by other languages.
// Spawning a prcoess gives a separate memory for the task so that third-party binary fails or leaks memory, the go program keep alive.
func SpawningProcessCaller(){
	cmd := exec.Command("date")
	dateOut, err := cmd.Output()
	if err != nil{
		panic(err)
	}
	fmt.Println("Date>")
	fmt.Println(string(dateOut))

	_, err = exec.Command("date", "-x").Output()
	if err != nil{
		if e, ok := errors.AsType[*exec.Error](err); ok{
			fmt.Println("Error", e)
		}else if e, ok := errors.AsType[*exec.ExitError](err); ok{
			exitcode := e.ExitCode()
			fmt.Println("Exited with rc=", exitcode)
		}else{
			panic(err)
		}
	}

	grepCpmd := exec.Command("grep", "hello")
    grepIn, _ := grepCpmd.StdinPipe()
	grepOut, _ := grepCpmd.StdoutPipe()
	grepCpmd.Start()

	io.WriteString(grepIn, "hello grep\nthis is golang")
	grepIn.Close()
	outbyetes, _ := io.ReadAll(grepOut)
	fmt.Println("Grep out:", string(outbyetes))

	lsCmd := exec.Command("bash", "-c", "ls -l -h")
    lsOut, err := lsCmd.Output()
	if err != nil{
		panic(err)
	}
	fmt.Println("ls out: \n", string(lsOut))
}

// ====================================================================== SCENARIO =======================================================

// Go HTTP server handles incoming user uploads, authentication, and network traffic, while spawning an external ffmpeg process does the heavy video encoding.
// Since there is no pure go-equivalent to handle video encoding without embeding other libraries and isolating the heavy tasks from the running server
// protects and stays the server alive, spawning a process is to handle this task is the best solution.

// func generateThumbnailHandler(w http.ResponseWriter, r *http.Request){
// 	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
//     defer cancel()

// 	inputPath := "/a/b/vide.mp4"
// 	outputPath := "/c/d/processedthmb.jpg"

// 	// 2. Spawn ffmpeg as a separate OS process to extract 1 frame at the 2-second mark
// 	cmd := exec.CommandContext(ctx,
// 		"ffmpeg",
// 		"-y",               // Overwrite output file if it exists
// 		"-ss", "00:00:02",  // Seek to 2 seconds
// 		"-i", inputPath,    // Input file
// 		"-vframes", "1",    // Grab a single frame
// 		outputPath,
// 	)

// 	var stderr = bytes.Buffer 
// 	cmd.Stderr = &stderr

// 	if err := cmd.Run(); err != nil {
// 		if ctx.Err() == context.DeadlineExceeded {
// 			http.Error(w, "Video processing timed out", http.StatusGatewayTimeout)
// 			return
// 		}
// 		fmt.Printf("ffmpeg failed: %v | details: %s\n", err, stderr.String())
// 		http.Error(w, "Invalid video file", http.StatusBadRequest)
// 		return
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	w.Write([]byte("Thumbnail created successfully"))

// }