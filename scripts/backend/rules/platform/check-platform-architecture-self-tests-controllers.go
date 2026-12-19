package main

func checkerSelfTestTypedControllerPipelineCheckerSelfTestFailed() []string {
	var violations []string
	if len(controllerPipelineSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nimport \"net/http\"\ntype Controller struct{}\nfunc (*Controller) Get(w http.ResponseWriter, r *http.Request) { run(w, r) }\nfunc (*Controller) run(w http.ResponseWriter, r *http.Request) { pipeline.RunStruct(w, r) }"))) != 0 ||
		len(controllerPipelineSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nimport \"net/http\"\ntype Controller struct{}\nfunc (*Controller) Get(w http.ResponseWriter, r *http.Request) {}"))) == 0 {
		violations = append(violations, "typed controller pipeline checker self-test failed")
	}
	return violations
}

func checkerSelfTestControllerArchitectureCheckerSelfTestFailed() []string {
	var violations []string
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/get.go", []byte("package impl\nimport \"database/sql\"\nfunc (*Controller) Get() {}"))) == 0 ||
		len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nfunc New() {}"))) != 0 {
		violations = append(violations, "controller architecture checker self-test failed")
	}
	return violations
}

func checkerSelfTestAnonymousControllerDTOCheckerSelfTestFailed() []string {
	var violations []string
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nfunc (*Controller) Get() { _ = struct { ID string }{ID: \"id\"} }"))) == 0 {
		violations = append(violations, "anonymous controller DTO checker self-test failed")
	}
	return violations
}

func checkerSelfTestManualControllerBodyDecodingCheckerSelfTestFailed() []string {
	var violations []string
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte("package impl\nimport \"encoding/json\"\nfunc (*Controller) Get(r *http.Request) { _ = json.NewDecoder(r.Body) }"))) == 0 {
		violations = append(violations, "manual controller body decoding checker self-test failed")
	}
	return violations
}

func checkerSelfTestManualControllerPathExtractionCheckerSelfTestFailed() []string {
	var violations []string
	if len(controllerSourceViolations("services/example/internal/app/controller/item/impl/item.go", []byte(`package impl
import "net/http"
func (*Controller) Get(w http.ResponseWriter, r *http.Request) { _ = r.PathValue("id") }`))) == 0 {
		violations = append(violations, "manual controller path extraction checker self-test failed")
	}
	return violations
}

func checkerSelfTestControllerImplementationLayoutCheckerSelfTestFailed() []string {
	var violations []string
	if controllerImplementationFilesIssue("authentication", []string{"authentication.go"}) != "" ||
		controllerImplementationFilesIssue("authentication", []string{"get.go", "login.go"}) == "" ||
		controllerImplementationFilesIssue("authentication", []string{"authentication.go", "helpers.go"}) == "" ||
		controllerImplementationFilesIssue("authentication", nil) == "" {
		violations = append(violations, "controller implementation layout checker self-test failed")
	}
	return violations
}

func checkerSelfTestControllerAccessContractCheckerSelfTestFailed() []string {
	var violations []string
	if controllerAccessLayoutIssue("identity", "account", "restricted", []string{"account.go"}, true, []string{"account.go"}) != "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", []string{"receipt.go"}, true, []string{"receipt.go"}) != "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", nil, true, []string{"receipt.go"}) == "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", []string{"receipt.go"}, false, nil) == "" ||
		controllerAccessLayoutIssue("audit", "receipt", "restricted", []string{"wrong.go"}, true, []string{"receipt.go"}) == "" ||
		controllerAccessLayoutIssue("identity", "account", "public", []string{"account.go"}, false, nil) == "" {
		violations = append(violations, "controller access contract checker self-test failed")
	}
	return violations
}
