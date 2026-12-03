// Package valinsertbst is a playground to validate some assumptions I have about binary search trees.
package valinsertbst

type Node struct {
	Value int
	Left  *Node
	Right *Node
}

func NewNode(value int, children ...(*Node)) *Node {
	if len(children) > 2 {
		panic("binary search trees cannot have more than two children")
	}

	var left *Node
	if len(children) >= 1 {
		left = children[0]
	}

	var right *Node
	if len(children) == 2 {
		right = children[1]
	}

	return &Node{
		Value: value,
		Left:  left,
		Right: right,
	}
}

func traverse(root *Node, cb func(node *Node)) {
	if root == nil {
		return
	}

	traverse(root.Left, cb)
	cb(root)
	traverse(root.Right, cb)
}

func list(root *Node) []int {
	var result []int
	traverse(root, func(node *Node) {
		result = append(result, node.Value)
	})
	return result
}

func insert(root *Node, value int) *Node {
	if root == nil {
		return NewNode(value)
	}

	if value > root.Value {
		root.Right = insert(root.Right, value)
	} else {
		root.Left = insert(root.Left, value)
	}

	return root
}

func min(root *Node) *Node {
	// non-recursive way: just keep going left like going down a linked list
	// curr := root
	// for curr != nil && curr.Left != nil {
	// 	curr = curr.Left
	// }

	if root == nil || root.Left == nil {
		return root
	}

	return min(root.Left)
}

func remove(root *Node, value int) *Node {
	if root == nil {
		return nil
	}

	// looking for the node to remove
	if value > root.Value {
		root.Right = remove(root.Right, value)
		return root
	} else if value < root.Value {
		root.Left = remove(root.Left, value)
		return root
	}

	// we found the value
	// (easy) case 1: 0 or 1 children
	if root.Right == nil {
		return root.Left
	} else if root.Left == nil {
		return root.Right
	}

	// case 2: 2 children
	// replace root w/ the minimum node on the right subtree
	minNode := min(root.Right)
	root.Value = minNode.Value
	root.Right = remove(root.Right, minNode.Value)

	return root
}
