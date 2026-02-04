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
			`abacaba`,
			`0 0 1 0 3 0 1`,
		},
		{
			`a`,
			`0`,
		},
		{
			`aabbb`,
			`0 1 0 0 0 `,
		},
		{
			`babaabbb`,
			`0 0 2 0 0 1 1 1 `,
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
