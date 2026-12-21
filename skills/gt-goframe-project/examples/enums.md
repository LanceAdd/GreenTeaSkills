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

## user_status.go

```go
package enums

const UserStatusEnums = "UserStatusEnums"

type UserStatus string

const (
	UserStatusActive   UserStatus = "ACTIVE"
	UserStatusInactive UserStatus = "INACTIVE"
)

var userStatusDescMap = map[UserStatus]string{
	UserStatusActive:   "ACTIVE",
	UserStatusInactive: "INACTIVE",
}

var userStatusZhCNDescMap = map[UserStatus]string{
	UserStatusActive:   "启用",
	UserStatusInactive: "停用",
}

func (s UserStatus) Code() string {
	return string(s)
}

func (s UserStatus) Desc(language ...string) string {
	if len(language) > 0 {
		switch language[0] {
		case ZhCn:
			return userStatusZhCNDescMap[s]
		default:
			return userStatusDescMap[s]
		}
	}
	return userStatusDescMap[s]
}

func (s UserStatus) Check() bool {
	_, ok := userStatusDescMap[s]
	return ok
}

func GetUserStatusItems() []UserStatus {
	return []UserStatus{
		UserStatusActive,
		UserStatusInactive,
	}
}

func GetUserStatusEnumItems(language ...string) []EnumItem {
	return []EnumItem{
		{Index: 0, Value: UserStatusActive.Code(), Desc: UserStatusActive.Desc(language...)},
		{Index: 1, Value: UserStatusInactive.Code(), Desc: UserStatusInactive.Desc(language...)},
	}
}
```
