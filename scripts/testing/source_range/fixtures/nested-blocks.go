package fixture

func Bootstrap() {
	// This brace is only a comment: }.
	if true {
		for range 1 {
			_ = map[string]string{"brace": "}"}
		}
	}
}

func Following() {}
