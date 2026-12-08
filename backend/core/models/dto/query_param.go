package dto

type QueryParamBase struct {
	Page  int `query:"page" json:"-"`
	Limit int `query:"limit" json:"-"`
}
