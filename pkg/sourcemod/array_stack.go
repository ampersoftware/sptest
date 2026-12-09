package sourcemod

func newArrayStack(blockSize int) *arrayStack {
	return &arrayStack{list: newArrayList(blockSize)}
}

// arrayStack is an ArrayStack: blocks pushed and popped at the top of a list.
type arrayStack struct {
	list *arrayList
}

// top returns the top block, and false when the stack is empty. pop removes it.
func (s *arrayStack) top(pop bool) ([]int32, bool) {
	count := len(s.list.blocks)
	if count == 0 {
		return nil, false
	}
	block := s.list.blocks[count-1]
	if pop {
		s.list.blocks = s.list.blocks[:count-1]
	}
	return block, true
}

// clone returns a deep copy.
func (s *arrayStack) clone() *arrayStack {
	return &arrayStack{list: s.list.clone()}
}
