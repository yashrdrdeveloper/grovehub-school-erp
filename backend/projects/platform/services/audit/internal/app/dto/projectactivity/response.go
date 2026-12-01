package projectactivity

type Response struct {
	Input
	ProjectID  string `json:"projectId"`
	WorkloadID string `json:"workloadId"`
}

type SearchPage struct {
	Records    []Response `json:"records"`
	PageNumber int        `json:"pageNumber"`
	RowSize    int        `json:"rowSize"`
	HasMore    bool       `json:"hasMore"`
}
