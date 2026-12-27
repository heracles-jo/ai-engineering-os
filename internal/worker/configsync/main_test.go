package configsync

import (
	"flag"
	"os"
	"runtime"
	"strconv"
	"testing"
)

// The tests that wait by the clock (the quiet time, the interval) do next to
// nothing meanwhile, and each holds one of the places the parallel tests run
// in: with three (the hosted macOS runner) all three were held by them for a
// quarter of the package's time. Where there are few processors there are
// twice as many places. With ten there are enough: neither six nor sixteen
// were faster than ten there, where the tests wait for each other in the file
// system. Who asks for a number (-parallel) gets that number.
func TestMain(m *testing.M) {
	flag.Parse()
	asked := false
	flag.Visit(func(f *flag.Flag) { asked = asked || f.Name == "test.parallel" })
	if n := places(runtime.GOMAXPROCS(0)); !asked {
		if err := flag.Set("test.parallel", strconv.Itoa(n)); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

// places is how many parallel tests run at a time on n processors.
func places(n int) int { return max(n, min(2*n, 8)) }

func TestFewProcessorsHaveMorePlacesForTests(t *testing.T) {
	t.Parallel()
	for n, want := range map[int]int{1: 2, 3: 6, 4: 8, 6: 8, 8: 8, 10: 10} {
		if got := places(n); got != want {
			t.Errorf("%d processors: %d places, want %d", n, got, want)
		}
	}
}
