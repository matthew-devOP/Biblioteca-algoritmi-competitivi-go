package main

import (
	. "fmt"
	"github.com/EndlessCheng/codeforces-go/main/testutil"
	"github.com/stretchr/testify/assert"
	"io"
	"io/ioutil"
	"path/filepath"
	"strings"
	"testing"
)

var customTestCases = [][2]string{
	{
		``,
		``,
	},
}

func Test(t *testing.T) {
	dir, _ := filepath.Abs(".")
	t.Logf("Current problem is [%s]", filepath.Base(dir))

	if len(customTestCases) > 0 && strings.TrimSpace(customTestCases[0][0]) != "" {
		tarCase := 0 // -1
		testutil.AssertEqualStringCase(t, customTestCases, tarCase, run)
		t.Log("======= custom =======")
	}

	tarCase := 0 // -1
	testutil.AssertEqualFileCaseWithName(t, dir, "in*.txt", "ans*.txt", tarCase, run)
}

// Comparare infinita / construire date hack
// Atentie: Daca compararea este corecta dar nu ai AC, verifica
// 1. Ai citit cu adevarat corect problema?
// 2. Ai gresit inputul/outputul (reciteste descrierea formatelor de intrare/iesire)
// 3. Exista cazuri limita neluate in considerare?
// 4. Datele depasesc valoarea maxima a int?
func TestCompare(_t *testing.T) {
	return
	testutil.DebugTLE = 0

	inputGenerator := func() string {
		//return ``
		rg := testutil.NewRandGenerator()
		rg.One() // daca nu sunt teste multiple, elimina
		n := rg.Int(1, 3)
		rg.NewLine()
		rg.IntSlice(n, 1, 5)
		return rg.String()
	}

	// Algoritm brute force
	runBF := func(in io.Reader, out io.Writer) {
		solve := func(Case int) {

		}

		T := 1
		Fscan(in, &T) //
		for Case := 1; Case <= T; Case++ {
			solve(Case)
		}

		_leftData, _ := ioutil.ReadAll(in)
		if _s := strings.TrimSpace(string(_leftData)); _s != "" {
			panic("Exista date necitite:\n" + _s)
		}
	}

	// Ruleaza mai intai runBF pe exemple pentru a verifica daca runBF este corect
	dir, _ := filepath.Abs(".")
	testutil.AssertEqualFileCaseWithName(_t, dir, "in*.txt", "ans*.txt", 0, runBF)
	//testutil.AssertEqualStringCase(t, customTestCases, 0, runBF)
	return

	testutil.AssertEqualRunResultsInf(_t, inputGenerator, runBF, run)

	// for hacking, write the hacked codes in runBF
	//testutil.AssertEqualRunResultsInf(_t, inputGenerator, run, runBF)
}

// Verificare infinita daca outputul este corect / construire date hack
// De obicei folosit pentru probleme cu special judge
func TestCheck(_t *testing.T) {
	return
	assert := assert.New(_t)
	_ = assert

	testutil.DebugTLE = 0

	inputGenerator := func() (string, testutil.OutputChecker) {
		rg := testutil.NewRandGenerator()
		rg.One() // daca nu sunt teste multiple, elimina
		n := rg.Int(1, 5)
		rg.NewLine()
		a := rg.IntSlice(n, 0, 5)
		return rg.String(), func(myOutput string) (_b bool) {
			// 检查 myOutput 是否符合题目要求
			// * 最好重新看一遍题目描述以免漏判 *
			// 对于 special judge 的题目，可能还需要额外跑个暴力来检查 myOutput 是否满足最优解等
			in := strings.NewReader(myOutput)

			myA := make([]int, n)
			for i := range myA {
				Fscan(in, &myA[i])
			}
			if !assert.EqualValues(a, myA) {
				return
			}

			return true
		}
	}

	target := 0
	testutil.CheckRunResultsInfWithTarget(_t, inputGenerator, target, run)

	//runHack := func(in io.Reader, out io.Writer) { }
	//testutil.CheckRunResultsInf(_t, inputGenerator, runHack)
}

func TestRE(_t *testing.T) {
	return
	testutil.DebugTLE = 0

	inputGenerator := func() (string, testutil.OutputChecker) {
		rg := testutil.NewRandGenerator()
		rg.One() // daca nu sunt teste multiple, elimina
		n := rg.Int(1, 5)
		rg.NewLine()
		rg.IntSlice(n, 0, 5)
		return rg.String(), func(myOutput string) bool { return true }
	}
	testutil.CheckRunResultsInfWithTarget(_t, inputGenerator, 0, run)
}
