<!-- markdownlint-configure-file
{"MD033":{"allowed_elements":["h1","a","img","br","p"]}} -->

<h1 align="center">
  <a href="https://github.com/whalesky-labs">
    <img src="https://avatars.githubusercontent.com/u/277389313?s=200&amp;v=4"
         width="128" height="128" alt="whalesky-labs">
  </a><br>
  快手电商开放平台 Go SDK
</h1>

<p align="center">
  由 <a href="https://github.com/whalesky-labs">whalesky-labs</a> 维护 ·
  多店铺授权、业务接口、消息推送与 SPI 验签
</p>

<p align="center">
  <a href="https://github.com/whalesky-labs/kwaishop-sdk-golang/releases/latest">
    <img src="https://img.shields.io/github/v/release/whalesky-labs/kwaishop-sdk-golang"
         alt="最新版本">
  </a>
  <a href="go.mod">
    <img src="https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&amp;logoColor=white"
         alt="Go 1.24 及以上">
  </a>
  <a href="docs/api.md">
    <img src="https://img.shields.io/badge/API-352-111827" alt="352 个 API">
  </a>
  <a href="docs/messages.md">
    <img src="https://img.shields.io/badge/Messages-64-0F766E" alt="64 种消息">
  </a>
</p>

<p align="center">
  <a href="#快速开始">快速开始</a> ·
  <a href="#安装">安装</a> ·
  <a href="docs/api.md">接口索引</a> ·
  <a href="docs/messages.md">消息索引</a> ·
  <a href="#接入指南">接入指南</a> ·
  <a href="CHANGELOG.md">变更记录</a> ·
  <a href="CONTRIBUTING.md">维护指南</a>
</p>

`kwaishop-sdk-golang` 提供 **26 个业务服务、352 个强类型方法和 64 种消息类型**，
覆盖商品、订单、售后、物流和快分销等场景。SDK 仅依赖 Go 标准库。

同一应用的多家店铺可以并发复用一个 `Client`。每次调用传入目标店铺的访问令牌，
SDK 负责签名、发送请求和解析响应。应用负责保存令牌、协调刷新和处理业务结果。

## 快速开始

使用 **Go 1.24 或更高版本**，在仓库根目录运行[离线示例](examples/quickstart/main.go)。
示例启动本地 HTTP 服务，模拟查询订单详情，无需应用凭据。

```sh
go run ./examples/quickstart
```

```text
店铺 示例店铺，订单 202110987654321
```

## 安装

在使用 Go Modules 的业务项目中安装 [v0.1.0][release]，需要最新版本时将 `@v0.1.0` 换成 `@latest`。

```sh
go get github.com/whalesky-labs/kwaishop-sdk-golang@v0.1.0
```

[release]: https://github.com/whalesky-labs/kwaishop-sdk-golang/releases/tag/v0.1.0

### 本地源码接入

本地开发时，可以通过 `replace` 引用 SDK 源码。
以下命令从 SDK 仓库根目录开始，在同级目录创建一个示例项目。

```sh
mkdir ../kwaishop-demo
cd ../kwaishop-demo
go mod init example.com/kwaishop-demo
sdk=github.com/whalesky-labs/kwaishop-sdk-golang
go mod edit -replace "$sdk=../kwaishop-sdk-golang"
go mod edit -require "$sdk@v0.0.0"
```

### 查询订单详情

将以下代码保存为示例项目的 `main.go`。设置环境变量后执行 `go run .`。
订单查询需要目标店铺的 `merchant_order` 权限。[授权与令牌](#授权与令牌)

| 环境变量 | 用途 |
| --- | --- |
| `KWAISHOP_APP_KEY` | 应用标识 |
| `KWAISHOP_APP_SECRET` | OAuth 换取和刷新令牌时使用的应用密钥 |
| `KWAISHOP_SIGN_SECRET` | 业务请求签名密钥 |
| `KWAISHOP_ACCESS_TOKEN` | 目标店铺的访问令牌 |
| `KWAISHOP_ORDER_ID` | 要查询的十进制订单号 |

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "strconv"
    "time"

    kwaishop "github.com/whalesky-labs/kwaishop-sdk-golang"
    "github.com/whalesky-labs/kwaishop-sdk-golang/services/order"
)

func main() {
    oid, err := strconv.ParseInt(os.Getenv("KWAISHOP_ORDER_ID"), 10, 64)
    if err != nil || oid <= 0 {
        log.Fatal("请将 KWAISHOP_ORDER_ID 设置为有效订单号")
    }
    client := kwaishop.NewClient(
        os.Getenv("KWAISHOP_APP_KEY"),
        os.Getenv("KWAISHOP_APP_SECRET"),
        os.Getenv("KWAISHOP_SIGN_SECRET"),
    )
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    token := os.Getenv("KWAISHOP_ACCESS_TOKEN")
    params := &order.DetailParams{Oid: oid}
    result, err := client.Order.Detail(ctx, token, params)
    if err != nil {
        log.Fatal(err)
    }
    if result.Data == nil || result.Data.OrderBaseInfo == nil {
        log.Fatal("响应缺少订单基础信息")
    }
    info := result.Data.OrderBaseInfo
    fmt.Println(info.Oid, info.SellerNick)
}
```

## 常用接口

按官方接口名查找 Go 方法。完整索引提供请求参数、返回类型、授权要求及权限组。[接口索引](docs/api.md)

| 场景 | 官方接口 | Go 方法 |
| --- | --- | --- |
| 获取店铺信息 | `open.shop.info.get` | [`client.Shop.InfoGet`](docs/api.md#店铺) |
| 查询商品列表 | `open.item.list.get` | [`client.Item.ListGet`](docs/api.md#商品) |
| 上传商品图片 | `open.item.image.upload` | [`client.Item.ImageUpload`](#文件上传) |
| 查询订单列表 | `open.order.cursor.list` | [`client.Order.CursorList`](docs/api.md#订单) |
| 查询订单详情 | `open.order.detail` | [`client.Order.Detail`](#查询订单详情) |
| 查询售后单 | `open.seller.order.refund.detail` | [`client.Refund.SellerOrderRefundDetail`](docs/api.md#售后退款) |

## 接入指南

### 授权与令牌

先在[接口索引](docs/api.md)确认目标接口是否需要用户授权，再选择令牌获取方式。

| 场景 | 调用方式 |
| --- | --- |
| 生成授权链接 | `client.Auth.AuthorizeURL(redirectURI, scopes, state)` |
| 用授权码换取店铺令牌 | `client.Auth.Exchange(ctx, code)` |
| 刷新店铺令牌 | `client.Auth.Refresh(ctx, refreshToken)` |
| 获取应用令牌 | `client.Auth.ClientCredentials(ctx)` |

1. 需要用户授权时，应用生成并保存随机 `state`，按权限组构造 `scopes`，
   例如 `[]string{"merchant_order"}`。引导用户访问授权链接。
2. 收到回调后校验 `state`，用 `code` 换取令牌。按店铺保存 `AccessToken`、
   `RefreshToken` 和到期时间，`ExpiresIn` 的单位为秒。
3. 同一店铺的刷新操作应串行执行。刷新成功后，同时保存新的访问令牌和刷新令牌。

无需用户授权的接口可使用应用令牌。两种方式均将 `token.AccessToken` 传给业务方法。
[授权实现](auth/auth.go)

### 请求参数与响应

- **签名** 默认使用 `HMAC_SHA256`，可通过 `kwaishop.WithSignMethod(kwaishop.MD5)` 切换。
- **可选参数** 指针为 `nil` 时省略该字段。`kwaishop.Ptr(false)` 可显式发送 `false`。
- **空参数** 无必填字段时允许传 `nil`，例如 `client.Shop.InfoGet(ctx, token, nil)`。
- **标识符** 响应中的 `kwaishop.ID` 以字符串保存，兼容 JSON 整数和带前导零的字符串。
- **超时** 默认 15 秒。可使用 `kwaishop.WithTimeout` 或 `kwaishop.WithHTTPClient`。
  SDK 禁止跟随 HTTP 重定向。[客户端选项](client.go)
- **扩展请求** 用 `client.Raw(ctx, verb, method, token, params)` 调用目录外的普通接口，
  成功时返回完整的 JSON 响应。

### 文件上传

从 `github.com/whalesky-labs/kwaishop-sdk-golang/services/item` 导入 `item`。
将原始图片字节赋给 `Content`，SDK 会将文件写入 multipart 表单顶层。

```go
params := &item.ImageUploadParams{
    ImgUrl:     sourceURL,
    UploadType: 1,
    ImgBytes:   &kwaishop.File{Name: "cover.jpg", Content: imageBytes},
}
result, err := client.Item.ImageUpload(ctx, token, params)
```

国补发票上传使用 `invoiceBytes` 字段。官方详情指定 GET 和 multipart 请求体，
真实网关对这一组合的支持仍需联调。[上传协议核对](docs/verification.md#文件上传)

### 错误处理

用 `errors.As` 区分以下错误，用 `errors.Is` 检查 `context.Canceled` 和
`context.DeadlineExceeded`。[错误类型定义](internal/api/errors.go)

| 错误类型 | 处理方式 |
| --- | --- |
| `*kwaishop.ValidationError` | 检查 `Field` 指向的配置或参数 |
| `*kwaishop.TransportError` | 查看底层网络错误或上下文状态 |
| `*kwaishop.HTTPError` | 检查 `StatusCode` |
| `*kwaishop.APIError` | 查看 `Result`、`Code`、`SubCode`、`ErrorMsg` 和 `SubMsg` |
| `*kwaishop.DecodeError` | 按 `Field` 核对响应结构 |

业务错误的 `Raw` 保留原始响应，`RateLimited()` 可识别已知限流码。
写操作超时后，先查询业务状态，再按接口的幂等规则决定是否重试。

### 消息与回调

- **消息解密** 将平台提供的 Base64 消息密钥和原始请求体传给 `message.Decode(privateKey, body)`。
  它支持单条和批量推送。已有明文时使用 `message.Parse(plain)`。[消息解析](message/message.go)
- **事件分发** 用 `event.Test` 识别心跳。调用 `event.Payload()` 获取业务数据，
  例如新增订单返回 `*message.OrderAddOrder`。未知事件保留原始 `Info` 字符串。[消息索引](docs/messages.md)
- **消息确认** 按 `EventID` 去重，整批处理成功后返回 `message.Acknowledgement`。
- **SPI 验签** 对采用网关签名规则的表单回调，`spi.Verify` 校验签名，
  `spi.Decode` 还会解析 JSON 字段 `param`。算法由接入方按配置指定。[SPI 实现](spi/spi.go)

## 从 PHP SDK 迁移

在[接口索引](docs/api.md)搜索原 PHP 类中的 `apiMethod`。例如 `OpenOrderDetail`
对应 `open.order.detail`，Go 端使用 `client.Order.Detail` 和 `order.DetailParams`。

| PHP 调用 | Go 调用 |
| --- | --- |
| `buildAuthorizeUrl` | `client.Auth.AuthorizeURL` |
| `getAccessToken` | `client.Auth.Exchange` |
| `refreshAccessToken` | `client.Auth.Refresh` |
| `getClientCredentialsToken` | `client.Auth.ClientCredentials` |
| `rawRequest` | `client.Raw` |

Go 端每次调用显式传入令牌。迁移时请按接口索引核对 HTTP 方法和权限组。
原 PHP SDK 中有 77 个接口的 HTTP 方法与本次公开目录不同。[核对记录](docs/verification.md)

## 参与贡献

提交前在仓库根目录运行 `make check` 和 `make race`。更新接口时请同步修改快照和生成结果。
[维护指南](CONTRIBUTING.md) · [变更记录](CHANGELOG.md)
