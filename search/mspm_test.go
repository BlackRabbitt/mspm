package mspm

import (
	"reflect"
	"strings"
	"testing"
)

var patterns = `
mspm
2
another
example
case
ball`

func TestMultiTermMatch(t *testing.T) {
	modelA := NewModel("Test1")
	words := strings.NewReader(patterns)
	modelA.Build(words)

	inputString := "mspm-algorithm is implemented to solve the problem of searching multiple keywords in an paragraph. For example in this test, if we search for mspm in this input string, the algorithm should return 2. Another TBD important thing is this algorithm is case-sensitive, i.e., if I search for 'Case' in this document then I will get 0 as an output but if I search for 'case' it will return me 2 instead of 4(ignoring Case)"
	document := strings.NewReader(inputString)
	output, err := modelA.MultiTermMatch(document)

	if err != nil {
		t.Log("Error must be nil")
	}

	if 4 != len(output) {
		t.Log("Test length of output")
		t.Errorf("Expected: %d, Got: %d", 4, len(output))
		t.Log(output)
	}

	if 2 != output["mspm"] {
		t.Log("Test count of 'mspm' keyword appearing in document")
		t.Errorf("Expected: %d, Got: %d", 2, output["mspm"])
	}

	if 2 != output["2"] {
		t.Log("Test count of number '2' keyword appearing in document")
		t.Errorf("Expected: %d, Got: %d", 2, output["2"])
	}

	if 1 != output["example"] {
		t.Log("Test count of 'example' keyword appearing in document")
		t.Errorf("Expected: %d, Got: %d", 2, output["example"])
	}

	if 2 != output["case"] {
		t.Log("Test for case sensitive")
		t.Errorf("Expected: %d, Got: %d", 2, output["case"])
	}

	if 0 != output["Case"] {
		t.Log("Test for case sensitive")
		t.Errorf("Expected: %d, Got: %d", 0, output["Case"])
	}
}

func TestMultiTermMatchOverlappingPrefixes(t *testing.T) {
	tests := []struct {
		name     string
		patterns string
		document string
		expected Output
	}{
		{"term at the end that starts a longer one", "he\nhers", "she", Output{"he": 1}},
		{"term of one byte that starts a longer one", "a\nab", "a b", Output{"a": 1}},
		{"term after an unfinished one", "abc\nx", "abx", Output{"x": 1}},
		{"term inside an unfinished one", "ab", "aab", Output{"ab": 1}},
		{"longest term wins", "he\nhers", "hers", Output{"hers": 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := NewModel(tt.name)
			model.Build(strings.NewReader(tt.patterns))

			output, err := model.MultiTermMatch(strings.NewReader(tt.document))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(tt.expected, output) {
				t.Errorf("Expected: %v, Got: %v", tt.expected, output)
			}
		})
	}
}
