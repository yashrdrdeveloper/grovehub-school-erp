package impl

import (
	"grovehub/services/identity/internal/app/controller/projectcatalog/restricted"
	controller "grovehub/services/identity/internal/app/controller/projectcatalog/restricted/impl"
)

func (b *composition) newProjectControllers(repositories repositories) restricted.ProjectCatalogController {
	return controller.New(repositories.projectCatalog, repositories.projectCatalog, repositories.projectCatalog, repositories.projectCatalogValidator)
}
