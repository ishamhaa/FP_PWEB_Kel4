package maps

import (
	"encoding/json"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
)

func MetaRepo(limit, page int, total int64, query any) *dto.MetaRepo {

	meta := &dto.MetaRepo{
		Limit:    limit,
		Page:     page,
		TotalRow: total,
	}

	// hanya set Query kalau hasil JSON-nya bukan kosong
	if b, err := json.Marshal(query); err == nil {
		if s := string(b); s != "{}" && s != "null" {
			meta.Query = query
		}
	}

	return meta
}
