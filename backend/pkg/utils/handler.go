package utils

func CalcTotalPage(total int64, limit int) int {
	if limit <= 0 || total <= 0 {
		return 0
	}
	return int((total + int64(limit) - 1) / int64(limit))
}

func PageAndLimit(page, limit int) (int, int) {
	p := page
	l := limit
	if limit <= 0 || limit > 100 {
		l = 10
	}
	if page <= 0 {
		p = 1
	}
	return p, l
}
