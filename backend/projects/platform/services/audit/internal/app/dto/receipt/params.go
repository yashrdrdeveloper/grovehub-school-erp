package receipt

type Params struct {
	ProjectID string `path:"projectId"`
	TenantID  string `path:"tenantId"`
}

type GetParams struct {
	ProjectID   string `path:"projectId"`
	TenantID    string `path:"tenantId"`
	ExecutionID string `path:"executionId"`
}
