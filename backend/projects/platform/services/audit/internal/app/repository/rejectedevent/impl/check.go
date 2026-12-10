package impl

import "grovehub/services/audit/internal/app/repository/rejectedevent/constants/query"

func (r *Repository) Check() error {
	return r.db.Exec(query.CheckStorage).Error
}
