# enums 示例

## consts.go

```go
package enums

const (
	ZhCn = "zh-CN"
	EnUs = "en-US"
)
```

## enums_item.go

```go
package enums

type EnumItem struct {
	Index int    `json:"index" description:"枚举下标"`
	Value any    `json:"value" description:"枚举值"`
	Desc  string `json:"desc" description:"枚举描述"`
}
```

## vessel_type.go

```go
package enums

const VesselTypeEnums = "VesselTypeEnums"

type VesselType string

const (
	VesselTypeOil       VesselType = "OIL"       // 油轮
	VesselTypeLng       VesselType = "LNG"       // 天然气船
	VesselTypeContainer VesselType = "CONTAINER" // 集装箱船
	VesselTypeCarrier   VesselType = "CARRIER"   // 散货船
	VesselTypeOther     VesselType = "OTHER"     // 其他
)

var vesselTypeDescMap = map[VesselType]string{
	VesselTypeOil:       "OIL",
	VesselTypeLng:       "LNG",
	VesselTypeContainer: "CONTAINER",
	VesselTypeCarrier:   "CARRIER",
	VesselTypeOther:     "OTHER",
}

var vesselTypeZhCNDescMap = map[VesselType]string{
	VesselTypeOil:       "油轮",
	VesselTypeLng:       "天然气船",
	VesselTypeContainer: "集装箱船",
	VesselTypeCarrier:   "散货船",
	VesselTypeOther:     "其他",
}

func (vt VesselType) Code() string {
	return string(vt)
}

func (vt VesselType) Desc(language ...string) string {
	if len(language) > 0 {
		switch language[0] {
		case ZhCn:
			return vesselTypeZhCNDescMap[vt]
		default:
			return vesselTypeDescMap[vt]
		}
	}
	return vesselTypeDescMap[vt]
}

func (vt VesselType) Check() bool {
	_, ok := vesselTypeDescMap[vt]
	return ok
}

func GetVesselTypeItems() []VesselType {
	return []VesselType{
		VesselTypeOil,
		VesselTypeLng,
		VesselTypeContainer,
		VesselTypeCarrier,
		VesselTypeOther,
	}
}

func GetVesselTypeEnumItems(language ...string) []EnumItem {
	return []EnumItem{
		{Index: 0, Value: VesselTypeOil.Code(), Desc: VesselTypeOil.Desc(language...)},
		{Index: 1, Value: VesselTypeLng.Code(), Desc: VesselTypeLng.Desc(language...)},
		{Index: 2, Value: VesselTypeContainer.Code(), Desc: VesselTypeContainer.Desc(language...)},
		{Index: 3, Value: VesselTypeCarrier.Code(), Desc: VesselTypeCarrier.Desc(language...)},
		{Index: 4, Value: VesselTypeOther.Code(), Desc: VesselTypeOther.Desc(language...)},
	}
}
```
