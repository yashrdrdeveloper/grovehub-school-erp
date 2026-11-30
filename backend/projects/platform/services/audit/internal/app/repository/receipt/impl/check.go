package impl

import "grovehub/services/audit/internal/app/repository/receipt/constants/query"

func (r *repository) Check() error {
	return r.db.Exec(query.CheckStorage).Error
}
