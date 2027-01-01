package context

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

/* We should think about context:
   -  whenever an operation crosses an API boundary, 
      spawns background goroutines, or performs I/O (like HTTP requests, database queries, or network calls) 
	  that might hang, time out, or become unnecessary if the caller disconnects
   -  if work shouldn't run forever or shouldn't keep running after the user stops waiting for it.
*/

func GoContext(){
	fmt.Println("Go context is running..")
}

func hello(w http.ResponseWriter, req *http.Request){
	ctx := req.Context()
	fmt.Println("Server: hanlder started.")
	defer fmt.Println("Server: handler ended.")

	select {
	case <-time.After(10*time.Second):
		fmt.Fprint(w, "hello there\n")
	case <-ctx.Done():
		err := ctx.Err()
		fmt.Println("Server:", err)
		internalError := http.StatusInternalServerError
		http.Error(w, err.Error(), internalError)
	}
}

/*
Imagine a user opens an e-commerce checkout page, clicks "Place Order," and immediately closes the browser tab (or loses mobile signal) before the request finishes.
Without context.Context, your backend keeps running a slow 5-second database query, calls a third-party payment or shipping API, and reserves inventory for a user who is no longer there. 
With context.Context, closing that browser tab cancels the entire chain of work in milliseconds.
*/

func checkoutHandler(w http.ResponseWriter, req *http.Request){
	ctx, cancel := context.WithTimeout(req.Context(), 3*time.Second)
	defer cancel()

	if err := checkInventoryInDB(ctx); err != nil{
		http.Error(w, "Connection cancelled or timed out", http.StatusRequestTimeout)
		return
	}

	fmt.Fprintln(w, "Order confirmed!")
}

// Simulating a slow database query that respects context cancellation
func checkInventoryInDB(ctx context.Context)error{
	select{
	case <- time.After(4*time.Second): // since the context has a 3 second deadline the second case would be executed and the connection would be aborted.
		fmt.Println("Data operation done with in 2 seconds")
		return nil
	case <-ctx.Done():
		fmt.Println("DB query aborted", ctx.Err())
		return ctx.Err()
	}
}

func ContextCaller(){
	fmt.Println("Server started at :8090")
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/data", checkoutHandler)
	http.ListenAndServe(":8090", nil)
}