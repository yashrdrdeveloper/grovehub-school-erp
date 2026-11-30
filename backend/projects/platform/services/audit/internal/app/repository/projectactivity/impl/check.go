package impl

import "grovehub/services/audit/internal/app/repository/projectactivity/constants/query"

func (r *repository) Check() error {
	return r.db.Exec(query.CheckStorage).Error
}
