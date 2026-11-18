package corecontract

type Counter struct {
	N int
}

func (c Counter) Value() int {
	return c.N
}

func (c *Counter) Inc() {
	c.N++
}

type ValueOuter struct {
	Counter
}

type PointerOuter struct {
	*Counter
}
