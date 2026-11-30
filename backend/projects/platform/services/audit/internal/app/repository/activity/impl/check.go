package impl

import "grovehub/services/audit/internal/app/repository/activity/constants/query"

func (r *Repository) Check() error {
	return r.db.Exec(query.CheckStorage).Error
}

func (r *Repository) CheckEventReceipts() error {
	return r.db.Exec(query.CheckEventReceipts).Error
}
