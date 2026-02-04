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
			`1 2
2 1 1
1 1 2`,
			`1
0 1 `,
		},
		{
			`0 1
1 1 1`,
			`0
0`,
		},
		{
			`15000 1
100 1 100`,
			`2999900
15000`,
		},
		{
			`3 2
2 2 5
1 1 10`,
			`4
2 1 `,
		},
		{
			`1000 7
1 1 1
1 1 1
1 1 1
1 1 1
1 1 1
1 1 1
1 1 1`,
			`285
143 143 143 143 143 143 142 `,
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
