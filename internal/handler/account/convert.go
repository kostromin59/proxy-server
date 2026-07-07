package account

import "proxy-server/internal/model"

func AccountToDTO(a model.Account) DTO {
	return DTO{
		Login:     a.Login,
		CreatedAt: a.CreatedAt,
	}
}

func AccountsToDTOs(accounts []model.Account) []DTO {
	dtos := make([]DTO, len(accounts))
	for i, a := range accounts {
		dtos[i] = AccountToDTO(a)
	}

	return dtos
}
