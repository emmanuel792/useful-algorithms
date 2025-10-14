package buffer_ring

type BufferRing struct {
	tail  int64
	head  int64
	size  int64
	stack []float64
}

func NewBufferRing(n int64) BufferRing {
	return BufferRing{
		tail:  0,
		head:  0,
		size:  n,
		stack: make([]float64, n),
	}
}

func (b *BufferRing) isEmpty() bool {
	return b.head == b.tail
}

func (b *BufferRing) isFull() bool {
	return (b.head+1)%b.size == b.tail
}

func (b *BufferRing) AddElement(element float64) {
	b.stack[b.head] = element
	b.head = (b.head + 1) % b.size
	if b.head == b.tail {
		b.tail = (b.tail + 1) % b.size
	}
}

func (b *BufferRing) GetElement() float64 {
	if b.isEmpty() {
		return 0
	}
	element := b.stack[b.tail]
	b.tail = (b.tail + 1) % b.size
	return element
}

func (b *BufferRing) GetStack() []float64 {

	var elements []float64
	for i := b.tail; i != b.head; i = (i + 1) % b.size {
		elements = append(elements, b.stack[i])
	}
	return elements
}
