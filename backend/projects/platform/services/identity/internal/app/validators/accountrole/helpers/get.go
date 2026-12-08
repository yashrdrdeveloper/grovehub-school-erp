package helpers

import dto "grovehub/services/identity/internal/app/dto/accountrole"

func NormalizeGet(request dto.GetRequest) (dto.GetRequest, error) {
	id, err := NormalizeID(request.Params.AccountID)
	if err != nil {
		return dto.GetRequest{}, err
	}
	request.Params.AccountID = id
	return request, nil
}
