package corecontract

type assertionResult struct {
	value     int
	ok        bool
	single    int
	completed bool
	recovered any
}

func observeAssertions() assertionResult {
	var i any = int(7)
	v, ok := i.(int)

	single := 0
	completed := false
	var recovered any
	assertSingle := func() {
		defer func() {
			recovered = recover()
		}()
		single = i.(int)
		completed = true
	}
	assertSingle()

	return assertionResult{
		value:     v,
		ok:        ok,
		single:    single,
		completed: completed,
		recovered: recovered,
	}
}
