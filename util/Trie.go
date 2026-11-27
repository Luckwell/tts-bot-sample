package util

type trieNode struct {
	isEnd    bool
	children map[rune]*trieNode
	word     string
}
type Trie struct {
	root *trieNode
}

func NewTrie() *Trie {
	return &Trie{
		root: &trieNode{
			children: make(map[rune]*trieNode),
		},
	}
}

func (trie *Trie) Add(word string) {
	currentNode := trie.root
	for _, r := range word {
		if nxt, ok := currentNode.children[r]; ok {
			currentNode = nxt
		} else {
			newNode := &trieNode{
				children: make(map[rune]*trieNode),
			}
			currentNode.children[r] = newNode
			currentNode = currentNode.children[r]
		}
	}
	currentNode.isEnd = true
	currentNode.word = word
}

func (trie *Trie) Get(word string) (string, bool) {
	currentNode := trie.root
	for _, r := range word {
		if nxt, ok := currentNode.children[r]; ok {
			currentNode = nxt
		} else {
			return "", false
		}
	}
	return currentNode.word, currentNode.isEnd
}

func (trie *Trie) StartsWith(word string) bool {
	currentNode := trie.root
	for _, r := range word {
		if nxt, ok := currentNode.children[r]; ok {
			currentNode = nxt
		} else {
			return false
		}
	}
	if len(currentNode.children) > 0 {
		return true
	} else {
		return false
	}
}


