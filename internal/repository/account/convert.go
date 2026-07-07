package account

import "proxy-server/internal/model"

func RecordToAccount(r Record) model.Account {
	return model.Account{
		Login:     r.Login,
		CreatedAt: r.CreatedAt,
	}
}

func RecordToAccountWithHash(r Record) model.AccountWithHash {
	return model.AccountWithHash{
		Account: RecordToAccount(r),
		Hash:    r.Hash,
	}
}

func RecordsToAccounts(records []Record) []model.Account {
	accounts := make([]model.Account, len(records))
	for i, r := range records {
		accounts[i] = RecordToAccount(r)
	}

	return accounts
}
