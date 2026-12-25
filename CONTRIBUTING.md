# 维护指南

[返回首页](README.md) · [变更记录](CHANGELOG.md) · [核对记录](docs/verification.md)

## 本地检查

开发环境需要 Go 1.24 及以上版本、Python 3.9 及以上版本和 Make。在仓库根目录执行以下命令。

```sh
make check
make race
```

`make check` 依次执行 `go vet`、单元测试、离线示例和生成文件一致性检查。
`make race` 使用 Go 的竞态检测器检查并发调用。以上检查使用仓库快照和本地模拟服务。

## 核对上游资料

使用 `curl` 读取开放平台公开文档。脚本从目录逐项读取接口、消息和嵌套结构，
比对仓库快照，并通过模拟网关回放带有 `result=1` 的官方响应示例。

```sh
make verify-docs
```

使用 JDK 的 `javap` 读取官方 Java SDK。将 `JAR` 指向本地文件。

```sh
make verify-java JAR=/path/to/kwaishop-sdk.jar
```

脚本检查重合接口的请求路径、HTTP 方法和顶层业务字段。嵌套结构按类短名匹配，
需人工复核同名类和字段差异。[核对方法与已知差异](docs/verification.md#java-字段核对)

## 更新接口和消息

| 快照 | 内容 |
| --- | --- |
| [api.json](resources/api.json) | 分类、接口名、请求方式、授权要求、权限组及业务字段 |
| [structures.json](resources/structures.json) | 结构 ID、名称和嵌套字段 |
| [events.json](resources/events.json) | 消息事件名、说明和业务字段 |

### 导出快照

使用空目录获取新数据。重复调试时复用同一 `cache` 目录可减少下载次数。

```sh
workdir=$(mktemp -d)
python3 cmd/sdkgen/verify_docs.py \
    --cache "$workdir/cache" \
    --export "$workdir/snapshot"
diff -ru resources "$workdir/snapshot"
```

当公开目录与仓库快照有差异时，脚本先导出文件，再以非零状态退出。检查新增、下线和字段变动，
核实后将变动同步到 `resources/`。新增分类时还需在[文档核对脚本](cmd/sdkgen/verify_docs.py)中维护包名映射。

### 重新生成

```sh
make generate
make check
make race
```

[生成器](cmd/sdkgen/main.py) 读取本地快照，生成客户端、各业务包、消息类型和两个索引。
源码链接按 `gofmt` 格式化后的行号生成。修改类型映射、命名或索引格式时，请编辑生成器。

接口或事件数量变化后，同步核对 [catalog_test.go](catalog_test.go)、首页和核对记录中的数量。
把快照、生成结果和相关说明放在同一次变更中。

## 文档检查

使用 GitHub 风格的 Markdown。代码块标明语言，仓库内链接使用相对路径，
Go 示例应能在引用本地模块的项目中编译。安装 `markdownlint-cli2` 后可运行以下检查。

```sh
markdownlint-cli2 '*.md' 'docs/*.md'
```

## 变更记录

将影响调用方或维护者的变化记入 [CHANGELOG.md](CHANGELOG.md) 的 `[Unreleased]`。
按新增、优化、修复、变更、安全、废弃或移除分组。涉及兼容性时说明受影响的方法和迁移步骤。
