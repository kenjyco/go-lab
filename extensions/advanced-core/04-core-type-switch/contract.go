package corecontract

type Count int

type result struct {
	label      string
	number     int
	text       string
	pointerNil bool
}

func classify(x any) result {
	switch v := x.(type) {
	case int:
		return result{label: "int", number: v}
	case string:
		return result{label: "string", text: v}
	case nil:
		return result{label: "nil-interface"}
	case *Count:
		return result{label: "count-pointer", pointerNil: v == nil}
	default:
		return result{label: "other"}
	}
}
