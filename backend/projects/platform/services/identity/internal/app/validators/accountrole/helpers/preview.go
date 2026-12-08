package helpers

import dto "grovehub/services/identity/internal/app/dto/accountrole"

func NormalizePreview(request dto.PreviewRequest) (dto.PreviewRequest, error) {
	id, err := NormalizeID(request.Params.AccountID)
	if err != nil {
		return dto.PreviewRequest{}, err
	}
	request.Params.AccountID = id
	request.RequestBody, err = NormalizeReplace(request.RequestBody)
	if err != nil {
		return dto.PreviewRequest{}, err
	}
	return request, nil
}

func ValidatePreview(request dto.PreviewRequest) error {
	return ValidateReplace(request.RequestBody)
}
