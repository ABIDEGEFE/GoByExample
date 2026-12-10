package goLog

import (
	"fmt"
	"log"
	"os"
	"bytes"
	"log/slog"
)

func GoGoLog(){
	fmt.Println("Go log is running")
}

func GoLogCaller(){
   log.Println("standard logger")

   log.SetFlags(log.LstdFlags | log.Lmicroseconds) // Update the global logger to include date, time, and microsecond precision
   log.Println("micro second")

   log.SetFlags(log.LstdFlags | log.Lshortfile) // Update the global logger to include the file where the log is from and the exact line it fires
   log.Println("Log file/line")

   mylog := log.New(os.Stdout, "my:", log.LstdFlags) // Creates a custom logger with prefix. Useful when we want to separte logs for different services such as 'AUTH:', 'Payment:'. It logs into stdout instead of stderr
   mylog.Println("From my log")
   mylog.SetPrefix("mylog:") // Swap out the previous prefix
   mylog.Println("check prefix")

   var buf bytes.Buffer
   buflog := log.New(&buf, "buf:", log.LstdFlags) // Point a memory buffer to hold logs with prefix
   buflog.Println("buffer log")
   fmt.Println("Buffer bytes", buf)
   fmt.Print("From buf log", buf.String(), "\n")


   jsonHanlder := slog.NewJSONHandler(os.Stderr, nil) // Structured log instead of plain text. Useful for machines(other external services) to parse and work with a certain program's log content
   myslog := slog.New(jsonHanlder)
   myslog.Info("formatted log")
   myslog.Info("hello again", "jey", "val", "age", 25, "ad")
}