package helpers

import (
	"strings"
)

func generatedRegistrationName(group routeGroup) string {
	tier := ""
	switch group.tier {
	case "public":
		tier = "Public"
	case "protected":
		tier = "Protected"
	case "restricted":
		tier = "Restricted"
	}
	return "register" + tier + strings.TrimSuffix(group.name, "Controller") + "Routes"
}

func exportedRegistrationName(group routeGroup) string {
	name := strings.TrimSuffix(group.name, "Controller")
	tier := strings.ToUpper(group.tier[:1]) + group.tier[1:]
	return tier + name + "Routes"
}

func groupImportAlias(group routeGroup) string {
	pkg := group.tier
	if pkg == "" {
		pkg = "controller"
	}
	if group.resource != "" {
		return group.resource + pkg
	}
	return pkg
}
