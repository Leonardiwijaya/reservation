package pagination

type Params struct {
	Page   int
	Limit  int
	Offset int
}

type Metadata struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func NewParams(page, limit int) Params {
	return Params{
		Page:   page,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}
}

func NewMetadata(page int, limit int, total int) Metadata {
	totalPages := 0

	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return Metadata{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
