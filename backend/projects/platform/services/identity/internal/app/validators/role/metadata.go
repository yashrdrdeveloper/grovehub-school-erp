package role

import roledto "grovehub/services/identity/internal/app/dto/role"

func NormalizeUpdateMetadata(request roledto.UpdateMetadata) (roledto.UpdateMetadata, error) {
	if request.Version < 1 {
		return roledto.UpdateMetadata{}, ErrInvalidVersion
	}
	draft, err := NormalizeCreateDraft(roledto.CreateDraft{Name: request.Name, Description: request.Description, Personas: request.Personas})
	if err != nil {
		return roledto.UpdateMetadata{}, err
	}
	request.Name = draft.Name
	request.Description = draft.Description
	request.Personas = draft.Personas
	return request, nil
}
