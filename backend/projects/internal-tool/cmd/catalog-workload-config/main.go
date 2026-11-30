// Command catalog-workload-config creates local-only, reviewable Registry provisioning.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/internal-tool/internal/catalogconfig"
)

func main() {
	if len(os.Args) != 5 {
		log.Fatal("usage: catalog-workload-config NEW_DIRECTORY INTERNAL_TOOL_PROJECT_UUID ENVIRONMENT_CODE TEMPLATE_UUID")
	}
	if err := catalogconfig.Generate(os.Args[1], os.Args[2], os.Args[3], os.Args[4]); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Development catalog configuration created in", os.Args[1])
}
