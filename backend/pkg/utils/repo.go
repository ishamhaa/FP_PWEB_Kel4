package utils

func GetOffset(limit, page int) int {
	return (page - 1) * limit
}
