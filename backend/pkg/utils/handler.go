package utils

func CalcTotalPage(total int64, limit int) int {
	if limit <= 0 || total <= 0 {
		return 0
	}
	return int((total + int64(limit) - 1) / int64(limit))
}

func PageAndLimit(page, limit int) (int, int) {
	p := 1
	l := 10
	if limit <= 0 || limit > 100 || page <= 0 {
		return p, l
	}
	return page, limit
}
