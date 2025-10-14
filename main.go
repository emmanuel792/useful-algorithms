package main

import (
	"fmt"
	buffer_ring "useful-algorithms/buffer-ring"
)

func main() {
	buffer := buffer_ring.NewBufferRing(5)
	buffer.AddElement(110)
	buffer.AddElement(111)
	buffer.AddElement(112)
	buffer.AddElement(113)
	buffer.AddElement(114)
	buffer.AddElement(115)
	buffer.AddElement(116)
	fmt.Println(buffer.GetStack())

}
