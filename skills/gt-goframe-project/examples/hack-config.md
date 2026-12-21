# hack/config.yaml 示例

```yaml
gfcli:
  build:
    name: "app"
    arch: "amd64"
    system: "linux,windows"
    version: "v1"
    path: "./target"
    extra: "-ldflags=\"-s -w\""
  gen:
    dao:
      - link: "mysql:root:12345678@tcp(127.0.0.1:3306)/app"
        path: "./internal/database/generate"
        stdTime: true
        withTime: true
        overwriteDao: true
        clear: true
        descriptionTag: false
        noModelComment: true
```
