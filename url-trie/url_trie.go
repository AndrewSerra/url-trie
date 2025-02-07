/*
 * Created on Fri Jan 17 2025
 *
 * Copyright © 2025 Andrew Serra <andy@serra.us>
 */

package urltrie

import (
	"fmt"
	"sort"
	"strings"
)

type Node struct {
	value    []string
	children []*Node
	handler  func()
}

func (n *Node) DFS(level int) {
	fmt.Printf("%s %s\n", strings.Repeat("-", level*2), n.value)

	for _, child := range n.Children() {
		child.DFS(level + 1)
	}
}

func (n Node) String() string {
	return fmt.Sprint(n.value)
}

func (n Node) Children() []*Node {
	return n.children
}

func (n *Node) Insert(url []string, depth int, handler func()) error {
	if len(url[depth:]) == 0 {
		return fmt.Errorf("no new path found for url %s", strings.Join(url, "/"))
	}

	fmt.Printf("depth: %s %s\n", strings.Repeat("-", depth*2), n.value)

	// Case 1: Current node's path is longer than the remaining URL segments
	if depth+len(url[depth:]) < len(n.value) {
		// Split current node and create a child with remaining segments
		childValue := n.value[depth+len(url[depth:]):]
		childHandler := n.handler
		n.handler = handler
		n.addChild(childValue, childHandler)
		n.value = n.value[:depth+len(url[depth:])]
		return nil
	}

	// Compare segments until we find a mismatch or reach the end
	for i, val := range url[depth:] {
		if i >= len(n.value) {
			// Case 2: URL has more segments than current node
			n.addChild(url[depth+len(n.value):], handler)
			return nil
		}

		if val != n.value[i] {
			// Case 3: Mismatch found - split the node
			// Create a new child with the remaining segments from current node
			newChild := &Node{
				value:    n.value[i:],
				children: n.children,
				handler:  n.handler,
			}

			// Update current node
			n.value = n.value[:i]
			n.children = []*Node{newChild}
			n.handler = nil

			// Add new path as a separate child
			n.addChild(url[depth+i:], handler)
			return nil
		}
	}

	// Case 4: URL segments match exactly with current node
	if len(url[depth:]) == len(n.value) {
		n.handler = handler
		return nil
	}

	// Case 5: Need to traverse deeper into the trie
	remainingDepth := depth + len(n.value)

	// Check existing children for matching prefix
	for _, child := range n.children {
		if child.value[0] == url[remainingDepth] {
			return child.Insert(url, remainingDepth, handler)
		}
	}

	// No matching child found, create a new one
	n.addChild(url[remainingDepth:], handler)
	return nil
}

func (n *Node) addChild(url []string, handler func()) {
	newNode := &Node{
		value:    url,
		children: make([]*Node, 0),
		handler:  handler,
	}
	n.children = append(n.children, newNode)
}

type UrlTrie struct {
	root *Node
}

func (u UrlTrie) String() string {
	return fmt.Sprint(u.root)
}

func NewUrlTrie(urls ...string) *UrlTrie {
	sort.Strings(urls)
	trie := &UrlTrie{
		root: nil,
	}

	for _, url := range urls {
		err := trie.Insert(url, nil)
		if err != nil {
			fmt.Println(err)
		}
	}

	return trie
}

func (u UrlTrie) Root() *Node {
	return u.root
}

func (u *UrlTrie) Insert(url string, handler func()) error {
	if len(url) == 0 {
		return fmt.Errorf("empty string passed for url")
	}

	url = strings.TrimPrefix(strings.TrimSpace(url), "/")

	if len(url) == 0 {
		return fmt.Errorf("root path found, skipping")
	}

	pathItems := strings.Split(url, "/")

	if u.root == nil {
		u.root = &Node{
			value:    pathItems,
			children: make([]*Node, 0),
			handler:  handler,
		}
		return nil
	}

	return u.root.Insert(pathItems, 0, handler)
}
