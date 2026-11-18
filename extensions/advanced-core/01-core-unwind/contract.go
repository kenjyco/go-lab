package corecontract

func caller(trace *[]string, recovered *any) {
	*trace = append(*trace, "caller:before")
	protected(trace, recovered)
	*trace = append(*trace, "caller:after")
}

func protected(trace *[]string, recovered *any) {
	defer func() {
		value := recover()
		*recovered = value
		if value == nil {
			*trace = append(*trace, "protected:recover:nil")
		} else {
			*trace = append(*trace, "protected:recover:probe")
		}
	}()

	*trace = append(*trace, "protected:before")
	leaf(trace)
	*trace = append(*trace, "protected:after")
}

func leaf(trace *[]string) {
	*trace = append(*trace, "leaf:start")
	defer func() {
		*trace = append(*trace, "leaf:defer:1")
	}()
	defer func() {
		*trace = append(*trace, "leaf:defer:2")
	}()
	return
}
