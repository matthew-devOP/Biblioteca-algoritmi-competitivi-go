package testutil

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ioFunc func(io.Reader, io.Writer)

type exReader struct {
	r   *strings.Reader
	cnt int
}

func (r *exReader) Read(b []byte) (n int, err error) {
	n, err = r.r.Read(b)
	if n == 0 {
		r.cnt++
		// funcția de bibliotecă va citi EOF-ul la final, aceasta este situația normală
		// dar dacă n == 0 apare de cel puțin două ori, atunci nu este normal
		if r.cnt >= 2 {
			fmt.Println("【AVERTISMENT】S-a citit prea mult conținut, verificați codul, de exemplu dimensiunea array-ului")
		}
	}
	return
}

func AssertEqualStringCaseWithPrefix(t *testing.T, testCases [][2]string, targetCaseNum int, runFunc ioFunc, prefix string) {
	if len(testCases) == 0 {
		t.Error("empty testcase")
		return
	}

	// de exemplu, -1 reprezintă ultimul caz de test
	if targetCaseNum < 0 {
		targetCaseNum += len(testCases) + 1
	}

	allPassed := true
	for curCaseNum, tc := range testCases {
		if targetCaseNum > 0 && curCaseNum+1 != targetCaseNum {
			continue
		}

		t.Run(fmt.Sprintf("%sCase %d", prefix, curCaseNum+1), func(t *testing.T) {
			input := removeExtraSpace(tc[0])
			const maxInputSize = 150
			inputInfo := input
			if len(inputInfo) > maxInputSize { // trunchiază intrarea prea lungă
				inputInfo = inputInfo[:maxInputSize] + "..."
			}
			expectedOutput := removeExtraSpace(tc[1])

			mockReader := &exReader{r: strings.NewReader(input)}
			mockWriter := &strings.Builder{}
			_f := func() { runFunc(mockReader, mockWriter) }
			if targetCaseNum == 0 && isTLE(_f) {
				allPassed = false
				t.Errorf("Time Limit Exceeded %d\n【输入】\n%s", curCaseNum+1, inputInfo)
				return
			}
			if targetCaseNum != 0 {
				_f()
			}

			// încă mai există conținut necitit
			if mockReader.r.Len() > 0 {
				t.Log("【AVERTISMENT】Există conținut necitit")
			}

			actualOutput := removeExtraSpace(mockWriter.String())
			if !assert.Equal(t, expectedOutput, actualOutput, "Wrong Answer %d\n【输入】\n%s", curCaseNum+1, inputInfo) {
				allPassed = false
				handleOutput(actualOutput)
			}
		})
	}

	// dacă există cazuri de test nereușite, vor fi afișate informații mai sus, returnăm direct aici
	if !allPassed {
		return
	}

	// dacă se testează un singur caz, continuăm să testăm toate cazurile
	if targetCaseNum > 0 {
		t.Logf("case %d is passed", targetCaseNum)
		AssertEqualStringCase(t, testCases, 0, runFunc)
		return
	}
}

func AssertEqualStringCase(t *testing.T, testCases [][2]string, targetCaseNum int, runFunc ioFunc) {
	AssertEqualStringCaseWithPrefix(t, testCases, targetCaseNum, runFunc, "")
}

func AssertEqualFileCaseWithName(t *testing.T, dir, inName, ansName string, targetCaseNum int, runFunc ioFunc) {
	inputFilePaths, err := filepath.Glob(filepath.Join(dir, inName))
	if err != nil {
		t.Fatal(err)
	}
	answerFilePaths, err := filepath.Glob(filepath.Join(dir, ansName))
	if err != nil {
		t.Fatal(err)
	}
	if len(inputFilePaths) != len(answerFilePaths) {
		t.Fatal("missing sample files")
	}
	if len(inputFilePaths) == 0 {
		t.Log("[WARN] empty test file")
		return
	}

	testCases := make([][2]string, len(inputFilePaths))
	for i, path := range inputFilePaths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		testCases[i][0] = string(data)
	}
	for i, path := range answerFilePaths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		testCases[i][1] = string(data)
	}

	AssertEqualStringCase(t, testCases, targetCaseNum, runFunc)
}

func AssertEqualFileCase(t *testing.T, dir string, targetCaseNum int, runFunc ioFunc) {
	AssertEqualFileCaseWithName(t, dir, "in*.txt", "ans*.txt", targetCaseNum, runFunc)
}

func AssertEqualCase(t *testing.T, rawText string, targetCaseNum int, runFunc ioFunc) {
	rawText = strings.TrimSpace(rawText)
	if rawText == "" {
		t.Fatal("rawText is empty")
	}

	sepInput := "inputCopy"
	if !strings.Contains(rawText, sepInput) {
		sepInput = "input"
	}
	sepOutput := "outputCopy"
	if !strings.Contains(rawText, sepOutput) {
		sepOutput = "output"
	}

	testCases := [][2]string{}
	examples := strings.Split(rawText, sepInput)
	for _, s := range examples {
		s = strings.TrimSpace(s)
		if s != "" {
			splits := strings.Split(s, sepOutput)
			testCases = append(testCases, [2]string{splits[0], splits[1]})
		}
	}

	AssertEqualStringCase(t, testCases, targetCaseNum, runFunc)
}

func AssertEqual(t *testing.T, rawText string, runFunc ioFunc) {
	AssertEqualCase(t, rawText, 0, runFunc)
}

// Comparare rezultate
// runFuncAC este logica brute-force sau logica deja acceptată, runFunc este logica curentă de testat
func AssertEqualRunResults(t *testing.T, inputs []string, targetCaseNum int, runFuncAC, runFunc ioFunc) {
	if len(inputs) == 0 {
		return
	}

	for curCaseNum, input := range inputs {
		if targetCaseNum > 0 && curCaseNum+1 != targetCaseNum {
			continue
		}

		input = removeExtraSpace(input)
		const maxInputSize = 150
		inputInfo := input
		if len(inputInfo) > maxInputSize { // trunchiază intrarea prea lungă
			inputInfo = inputInfo[:maxInputSize] + "..."
		}

		mockReader := strings.NewReader(input)
		mockWriterAC := &strings.Builder{}
		runFuncAC(mockReader, mockWriterAC)
		expectedOutput := removeExtraSpace(mockWriterAC.String())

		mockReader = strings.NewReader(input)
		mockWriter := &strings.Builder{}
		_f := func() { runFunc(mockReader, mockWriter) }
		if targetCaseNum == 0 && isTLE(_f) {
			t.Errorf("Time Limit Exceeded %d\nInput:\n%s", curCaseNum+1, inputInfo)
			continue
		} else if targetCaseNum != 0 {
			_f()
		}
		actualOutput := removeExtraSpace(mockWriter.String())

		t.Run(fmt.Sprintf("Case %d", curCaseNum+1), func(t *testing.T) {
			assert.Equal(t, expectedOutput, actualOutput, "Wrong Answer %d\nInput:\n%s", curCaseNum+1, inputInfo)
		})
	}
}

// Mod comparare infinită
// inputGenerator generează date de test aleatoare, runFuncAC este logica brute-force sau logica deja acceptată, runFunc este logica curentă de testat
func AssertEqualRunResultsInf(t *testing.T, inputGenerator func() string, runFuncAC, runFunc ioFunc) {
	for tc := 1; ; tc++ {
		input := inputGenerator()
		input = removeExtraSpace(input)

		mockReader := strings.NewReader(input)
		mockWriterAC := &strings.Builder{}
		runFuncAC(mockReader, mockWriterAC)
		expectedOutput := removeExtraSpace(mockWriterAC.String())

		mockReader = strings.NewReader(input)
		mockWriter := &strings.Builder{}
		if isTLE(func() { runFunc(mockReader, mockWriter) }) {
			t.Errorf("Time Limit Exceeded %d\n【输入】\n%s", tc, input)
			continue
		}
		actualOutput := removeExtraSpace(mockWriter.String())

		if DisableLogInput {
			assert.Equal(t, expectedOutput, actualOutput, "Wrong Answer %d", tc)
		} else {
			assert.Equal(t, expectedOutput, actualOutput, "Wrong Answer %d\n【输入】\n%s", tc, input)
		}

		// la fiecare putere a lui 2, afișăm câte cazuri de test au fost verificate
		if tc&(tc-1) == 0 {
			t.Logf("%d cases checked.", tc)
		}

		if Once {
			break
		}
	}
}

type OutputChecker func(string) bool

// Mod verificare infinită
// inputGenerator pe lângă returnarea datelor de intrare aleatoare, trebuie să returneze și o closure care primește rezultatul ieșirii runFunc și verifică dacă rezultatul ieșirii este corect pe baza datelor de intrare
func CheckRunResultsInfWithTarget(t *testing.T, inputGenerator func() (string, OutputChecker), targetCaseNum int, runFunc ioFunc) {
	tc := 1
	var input string
	var checker OutputChecker

	defer func() {
		if err := recover(); err != nil {
			t.Errorf("Runtime Error %d\nInput:\n%s", tc, input)
		}
	}()

	for ; ; tc++ {
		input, checker = inputGenerator()
		if targetCaseNum > 0 && tc != targetCaseNum {
			continue
		}

		input = removeExtraSpace(input)
		mockReader := strings.NewReader(input)
		mockWriter := &strings.Builder{}
		if isTLE(func() { runFunc(mockReader, mockWriter) }) {
			t.Errorf("Time Limit Exceeded %d\nInput:\n%s", tc, input)
			continue
		}
		actualOutput := removeExtraSpace(mockWriter.String())

		ok := checker(actualOutput)

		if DisableLogInput {
			assert.Truef(t, ok, "Wrong Answer %d", tc)
		} else {
			assert.Truef(t, ok, "Wrong Answer %d\nInput:\n%s\nOutput:\n%s", tc, input, actualOutput)
		}

		if targetCaseNum > 0 {
			if ok {
				CheckRunResultsInfWithTarget(t, inputGenerator, 0, runFunc)
			}
			return
		}

		// la fiecare putere a lui 2, afișăm câte cazuri de test au fost verificate
		if tc&(tc-1) == 0 {
			t.Logf("%d cases checked.", tc)
		}

		if Once {
			break
		}
	}
}

func CheckRunResultsInf(t *testing.T, inputGenerator func() (string, OutputChecker), runFunc ioFunc) {
	CheckRunResultsInfWithTarget(t, inputGenerator, 0, runFunc)
}
