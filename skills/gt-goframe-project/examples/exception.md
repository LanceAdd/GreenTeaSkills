# exception 示例

## registry.go

```go
package exception

import (
	"context"
	"sort"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
)

type CodeInfo struct {
	Code    int
	Message string
}

var codeRegistry []CodeInfo

func apiError(errorCode int, errorMessage string) gcode.Code {
	codeRegistry = append(codeRegistry, CodeInfo{Code: errorCode, Message: errorMessage})
	return gcode.New(errorCode, errorMessage, nil)
}

func All() []CodeInfo {
	items := append([]CodeInfo(nil), codeRegistry...)
	sort.Slice(items, func(i, j int) bool { return items[i].Code < items[j].Code })
	return items
}

func Duplicates() []int {
	counts := make(map[int]int, len(codeRegistry))
	for _, info := range codeRegistry {
		counts[info.Code]++
	}
	duplicates := make([]int, 0)
	for code, count := range counts {
		if count > 1 {
			duplicates = append(duplicates, code)
		}
	}
	sort.Ints(duplicates)
	return duplicates
}

func LogDuplicates(ctx context.Context) {
	duplicates := Duplicates()
	if len(duplicates) == 0 {
		return
	}
	g.Log().Errorf(ctx, "[EXCEPTION] duplicate error codes: %v", duplicates)
}
```

## errors.go（节选）

```go
package exception

var (
	TokenMissingError = apiError(50000, "token缺失")
	ParamInvalidError = apiError(50001, "无效的参数")
	DBError           = apiError(50002, "数据库错误")
	CacheError        = apiError(50003, "缓存错误")
	// ... 其余业务码同此：动作/状态 + Error 命名，消息写最终用户可见文案
)
```
