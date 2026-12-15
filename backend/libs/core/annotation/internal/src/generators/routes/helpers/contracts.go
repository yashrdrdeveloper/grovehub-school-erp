package helpers

type route struct {
	method               string
	verb                 string
	path                 string
	limit                int
	capability           string
	targetScope          string
	targetProjectSource  string
	targetTenantSource   string
	requireActor         bool
	requireAuthorization bool
	requireWorkload      bool
	requireProvider      bool
	requireIdentityProof bool
	identityProofTarget  string
	requireCSRF          bool
}

type routeGroup struct {
	name     string
	tier     string
	resource string
	access   string
	exposure string
	routes   []route
}

var verbs = map[string]bool{
	"GET": true, "POST": true, "PUT": true,
	"PATCH": true, "DELETE": true,
}

var accessTiers = []string{"public", "protected", "restricted"}
