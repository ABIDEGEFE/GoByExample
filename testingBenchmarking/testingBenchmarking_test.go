package testingBenchmarking

import (
	"testing"
	"fmt"
)

// Testing is evaluating our program to check whether it is able to produce the right(expected) result by giving it intentional inputs
func TestMinBasic(t *testing.T){
	ans := IntMin(2, -2)
	if ans != -2 {
		t.Errorf("IntMin(2, -2)= %d want= -2", ans)
	}
}

func TestMinTable(t *testing.T){
	var tests = []struct{
		a, b, want int
	}{
		{1, 3, 1},
		{2, 3, 2},
		{-1, 0, -1},
		{-9, -9, -9},
		{-8, -3, -8},
	}

	for _, tt := range tests{
		testname := fmt.Sprintf("%d,%d", tt.a, tt.b)
        t.Run(testname, func(t *testing.T){
			ans := IntMin(tt.a, tt.b)
			if ans != tt.want{
				t.Errorf("want %d Got %d", tt.want, ans)
			}
		})
	}
}

// Benchmarking is evaluating the program to determine how much space(memory) it needs to run the program and how fast the program is.
// it returns ns/op (nanosecond per operation), B/op(bytes per operation), alloc/op(Separately allocated memory per operation )
func BenchmarkMinInt(b *testing.B){
   for b.Loop(){
	IntMin(3, 4)
   }
}