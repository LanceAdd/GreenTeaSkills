package enums

type EnumItem struct {
	Index int    `json:"index" description:"枚举下标"`
	Value any    `json:"value" description:"枚举值"`
	Desc  string `json:"desc" description:"枚举描述"`
}
