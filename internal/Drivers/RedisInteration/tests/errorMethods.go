package tests

func setErrorMethods(flags []bool, methods []int) {
	for _, method := range methods {
		if method >= 0 && method < len(flags) {
			flags[method] = true
		}
	}
}
