# resp 示例

## paging_res.go

```go
package resp

import "github.com/gogf/gf/v2/frame/g"

type PageDataRes[T any] struct {
	g.Meta      `mime:"application/json"`
	Count       int64 `json:"count" dc:"总数量"`
	CurrentPage int   `json:"currentPage" dc:"当前页码"`
	PageSize    int   `json:"pageSize" dc:"每页数量"`
	Data        []T   `json:"data" dc:"数据列表"`
}

func NewPageDataRes[T any](count int64, currentPage int, pageSize int, data []T) PageDataRes[T] {
	return PageDataRes[T]{
		Count:       count,
		CurrentPage: currentPage,
		PageSize:    pageSize,
		Data:        data,
	}
}
```

## range_res.go

```go
package resp

import "github.com/gogf/gf/v2/frame/g"

type RangeDataRes[T any] struct {
	g.Meta `mime:"application/json"`
	Count  int64 `json:"count" dc:"总数量"`
	Range  []int `json:"range" dc:"范围"`
	Data   []T   `json:"data" dc:"数据列表"`
}

func NewRangeDataRes[T any](count int64, dataRange []int, data []T) RangeDataRes[T] {
	return RangeDataRes[T]{
		Count: count,
		Range: dataRange,
		Data:  data,
	}
}
```

## counter_res.go

```go
package resp

import "github.com/gogf/gf/v2/frame/g"

type CounterRes struct {
	g.Meta `mime:"application/json"`
	Count  int64 `json:"count" dc:"数量"`
}
```
