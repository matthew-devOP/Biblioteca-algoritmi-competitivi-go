package main

import (
	. "fmt"
	"github.com/EndlessCheng/codeforces-go/main/testutil"
	"io"
	"testing"
)

func Test(t *testing.T) {
	// TODO: Testează limitele inferioare și superioare ale parametrilor!
	customTestCases := [][2]string{
		{
			`BBBSSC
6 4 1
1 2 3
4`,
			`2`,
		},
		{
			`BBC
1 10 1
1 10 1
21`,
			`7`,
		},
		{
			`BSC
1 1 1
1 1 3
1000000000000`,
			`200000000001`,
		},
		{
			`B
0 1 1
1 1 1
0`,
			`0`,
		},
	}
	testutil.AssertEqualStringCase(t, customTestCases, 0, run)
}

// Test comparativ infinit
func Test2(t *testing.T) {
	return
	//rand.Seed(time.Now().UnixNano())
	inputGenerator := func() string {
		//return ``
		rg := testutil.NewRandGenerator()
		n := rg.Int(1, 10)
		rg.NewLine()
		rg.IntSlice(n, 1, n)
		//Println(rg.String())
		return rg.String()
	}

	// Algoritm brute force
	runBF := func(in io.Reader, out io.Writer) {
		//return
		var n int
		Fscan(in, &n)
		a := make([]int, n)
		for i := range a {
			Fscan(in, &a[i])
		}

		ans := 0

		Fprint(out, ans)
	}

	testutil.AssertEqualRunResultsInf(t, inputGenerator, runBF, run)
}
