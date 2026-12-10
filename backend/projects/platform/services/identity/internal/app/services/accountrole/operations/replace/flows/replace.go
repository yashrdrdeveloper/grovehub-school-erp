package flows

import "grovehub/services/identity/internal/app/repository/accountrole"

type Replace struct {
	Request    accountrole.Replacement
	Current    accountrole.Assignment
	RoleIDs    []string
	Candidates []accountrole.Candidate
	NoChange   bool
	Result     accountrole.Assignment
}
