package valinsertbst

import (
	"reflect"
	"slices"
	"testing"
)

func TestList(t *testing.T) {
	type Example struct {
		Input    *Node
		Expected []int
	}

	examples := []Example{
		{
			Input:    NewNode(4, nil, NewNode(6)),
			Expected: []int{4, 6},
		},
	}

	for i, example := range examples {
		output := list(example.Input)
		if !slices.Equal(output, example.Expected) {
			t.Errorf("failed case %d, expected %+v but got %+v", i, example.Expected, output)
		}
	}
}

func TestInsert(t *testing.T) {
	type Example struct {
		Root     *Node
		Insert   []int
		Expected []int
	}

	examples := []Example{
		{
			Root:     NewNode(4),
			Insert:   []int{6, 5, 7},
			Expected: []int{4, 5, 6, 7},
		},
	}

	for i, example := range examples {
		for _, v := range example.Insert {
			example.Root = insert(example.Root, v)
		}

		output := list(example.Root)
		if !slices.Equal(output, example.Expected) {
			t.Errorf("failed case %d, expected %+v but got %+v", i, example.Expected, output)
		}
	}
}

func TestMin(t *testing.T) {
	type Example struct {
		Input    *Node
		Expected *Node
	}

	examples := []Example{
		{
			Input:    NewNode(4, NewNode(3), NewNode(5, NewNode(4))),
			Expected: NewNode(3),
		},
		{
			Input:    NewNode(0),
			Expected: NewNode(0),
		},
		{
			Input:    nil,
			Expected: nil,
		},
	}

	for i, example := range examples {
		output := min(example.Input)
		if !reflect.DeepEqual(output, example.Expected) {
			t.Errorf("failed case %d, expected %+v but got %+v", i, example.Expected, output)
		}
	}
}

func TestRemove(t *testing.T) {
	type Example struct {
		Input    *Node
		Remove   int
		Expected *Node
	}

	examples := []Example{
		// case 1: 0 or 1 children
		{
			Input:    NewNode(4, NewNode(3, NewNode(2)), NewNode(6, NewNode(5), NewNode(7))),
			Remove:   2,
			Expected: NewNode(4, NewNode(3), NewNode(6, NewNode(5), NewNode(7))),
		},
		// case 2: 2 children
		{
			Input:    NewNode(4, NewNode(3, NewNode(2)), NewNode(6, NewNode(5), NewNode(7))),
			Remove:   4,
			Expected: NewNode(5, NewNode(3, NewNode(2)), NewNode(6, nil, NewNode(7))),
		},
		// could not find element, expect no changes
		{
			Input:    NewNode(4, NewNode(3, NewNode(2)), NewNode(6, NewNode(5), NewNode(7))),
			Remove:   -1,
			Expected: NewNode(4, NewNode(3, NewNode(2)), NewNode(6, NewNode(5), NewNode(7))),
		},
	}

	for i, example := range examples {
		example.Input = remove(example.Input, example.Remove)
		if !reflect.DeepEqual(example.Input, example.Expected) {
			t.Errorf("failed case %d, expected %+v but got %+v", i, example.Expected, example.Input)
		}
	}
}
