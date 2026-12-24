// Package mspm provides model that will have collection of trieNodes that represent the patterns to be searched in a document.
package mspm

import (
	"bufio"
	"io"
	"io/ioutil"

	"github.com/BlackRabbitt/mspm/ds/trie"
)

// M represents mspm-model.
type M struct {
	Name     string // Name representing mspm model
	trieNode *trie.HashNode
}

// Output defines the output of mspm.
// string - Term found in document
// int32 - Count of term in that document
type Output map[string]int32

// NewModel will return a fresh new model
func NewModel(name string) *M {
	return &M{Name: name, trieNode: trie.NewHashNode()}
}

// Build trie datastructure that accepts multiline list of words.
func (model *M) Build(words io.Reader) {
	scanner := bufio.NewScanner(words)
	for scanner.Scan() {
		model.trieNode.Insert(scanner.Bytes())
	}
}

// MultiTermMatch returns all the trie-terms found in document.
func (model *M) MultiTermMatch(document io.Reader) (output Output, err error) {
	output = make(map[string]int32)
	content, err := ioutil.ReadAll(document)

	if err != nil {
		return
	}

	for start := 0; start < len(content); {
		// end is where the longest term that begins at start ends.
		end := start
		tNode := model.trieNode
		for level := start; level < len(content); level++ {
			if tNode = tNode.Children[content[level]]; tNode == nil {
				break
			}
			if tNode.FinalState {
				end = level + 1
			}
		}

		if end == start {
			start++
			continue
		}
		output[string(content[start:end])]++
		start = end
	}
	return
}
