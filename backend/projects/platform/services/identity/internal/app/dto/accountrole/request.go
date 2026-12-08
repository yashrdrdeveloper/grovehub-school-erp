package accountrole

type Replace struct {
	Version          int64    `json:"version"`
	PrimaryRoleID    string   `json:"primaryRoleId"`
	SecondaryRoleIDs []string `json:"secondaryRoleIds"`
}
