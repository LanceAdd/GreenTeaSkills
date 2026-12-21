# boot 示例

## main.go

```go
package main

import (
	_ "app/internal/logic"

	"app/internal/cmd"
	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
```

## internal/cmd/cmd.go

```go
package cmd

import (
	"context"

	_ "app/internal/boot"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
)

var Main = gcmd.Command{
	Name:  "main",
	Usage: "main",
	Brief: "start http server",
	Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
		s := g.Server()
		s.Group("/", func(group *ghttp.RouterGroup) {
			group.Middleware(AuthRequired, ghttp.MiddlewareHandlerResponse)
			group.Bind(
				// 各模块 controller 的 NewV1()
			)
		})
		s.SetSwaggerUITemplate(SwaggerUITemplate())
		s.Run()
		return nil
	},
}
```

## internal/boot/boot.go

```go
package boot

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"

	"app/internal/exception"
	"app/internal/modules/xxx"

	"github.com/gogf/gf/v2/os/gctx"
)

var ctx = gctx.New()

func init() {
	exception.LogDuplicates(ctx)
	xxx.Start(ctx)
}
```
