package main

func checkerSelfTestOperationRootCheckerSelfTestFailed() []string {
	var violations []string
	if validateOperationRoot("create", []string{"create.go"}) != "" ||
		validateOperationRoot("create", []string{"create.go", "helpers.go"}) == "" {
		violations = append(violations, "operation root checker self-test failed")
	}
	return violations
}

func checkerSelfTestOperationContractCheckerSelfTestFailed() []string {
	var violations []string
	if operationContractSourceViolation("package create\ntype Operation interface { Create() error }\ntype Request struct { ID string }") != "" ||
		operationContractSourceViolation("package create\ntype operation struct{}\nfunc (operation *operation) Create() error { return nil }") == "" {
		violations = append(violations, "operation contract checker self-test failed")
	}
	return violations
}

func checkerSelfTestResourceRootCheckerSelfTestFailed() []string {
	var violations []string
	if validateResourceRoot("account", []string{"account.go"}) != "" ||
		validateResourceRoot("account", []string{"account.go", "helpers.go"}) == "" {
		violations = append(violations, "resource root checker self-test failed")
	}
	return violations
}

func checkerSelfTestPublicClientImplementationCheckerSelfTestFailed() []string {
	var violations []string
	if len(publicClientSourceViolations("backend/projects/platform/services/example/client/widget/widget.go", []byte("package widget\ntype Client interface { Get() error }\nvar New = implementation.New"))) != 0 ||
		len(publicClientSourceViolations("backend/projects/platform/services/example/client/widget/widget.go", []byte("package widget\ntype Client interface { Get() error }\nfunc New() Client { return nil }"))) == 0 ||
		len(publicClientSourceViolations("backend/projects/platform/services/example/client/widget/widget.go", []byte("package widget\ntype Client interface { Get() error }\ntype implementation struct{}\nfunc (implementation) Get() error { return nil }"))) == 0 {
		violations = append(violations, "public Client implementation checker self-test failed")
	}
	return violations
}

func checkerSelfTestConstantsPackageFunctionCheckerSelfTestFailed() []string {
	var violations []string
	if constantsFunctionSourceViolation("package constants\nfunc Lookup() bool { return true }") == "" ||
		constantsFunctionSourceViolation("package constants\nconst Value = 1") != "" {
		violations = append(violations, "constants-package function checker self-test failed")
	}
	return violations
}
