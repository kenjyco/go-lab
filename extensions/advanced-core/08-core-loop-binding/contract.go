package corecontract

func loopBindings() []int {
	values := []int{2, 5}
	var v int
	_ = v
	var readers []func() int
	for _, v := range values {
		readers = append(readers, func() int { return v })
	}
	return []int{readers[0](), readers[1]()}
}
