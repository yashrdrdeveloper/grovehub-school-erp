package impl

import "grovehub/services/audit/internal/app/repository/projectactivity/constants/query"

func (repository *Repository) Check() error {
	return repository.db.Exec(query.CheckStorage).Error
}
