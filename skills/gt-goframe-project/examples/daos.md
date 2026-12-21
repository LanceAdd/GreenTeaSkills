# daos / rows 示例

## rows/role_permission_codes.go

```go
package rows

type RolePermissionCodes struct {
	Id          int64    `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}
```

## daos/user_role_permission.go

```go
package daos

import (
	"context"

	"app/internal/database/rows"
	"github.com/gogf/gf/v2/frame/g"
)

func GetRolePermissionCodesByUserId(ctx context.Context, userId int64) ([]*rows.RolePermissionCodes, error) {
	var roles []*rows.RolePermissionCodes
	err := g.Model("user_role as ur").
		LeftJoin("role as r", "ur.role_id = r.id").
		LeftJoin("role_permission as rp", "rp.role_id = r.id").
		LeftJoin("permission as p", "p.id = rp.permission_id").
		Fields("r.id as id", "r.name as name", "JSON_ARRAYAGG(p.code ORDER BY p.code) AS permissions").
		Group("r.id", "r.name").
		Where("ur.user_id", userId).
		Scan(&roles)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		roles = make([]*rows.RolePermissionCodes, 0)
	}
	return roles, nil
}
```
