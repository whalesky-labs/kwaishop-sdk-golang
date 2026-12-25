# 快手电商 Go SDK 核对记录

[返回首页](../README.md) · [接口索引](api.md) · [消息索引](messages.md) · [复核步骤](../CONTRIBUTING.md#核对上游资料)

核对日期为 **2026 年 12 月 25 日**。接口范围、请求方式和字段定义以公开目录和接入指南为准。
Java SDK 用于比对协议与类型，原 PHP SDK 用于确认迁移差异。业务调用测试使用本地模拟网关。

## 覆盖范围

| 对象 | 数量 | 核对结果 |
| --- | ---: | --- |
| 业务分类 | 26 | 每个分类对应一个 Go 服务 |
| 公开 API | 352 | GET 201 个，POST 151 个 |
| 授权方式 | 352 | 322 个需要用户授权，30 个可用应用令牌 |
| 消息事件 | 64 | 每个已知事件都有对应的 Go 类型 |
| 嵌套结构 | 562 | 按结构 ID 递归展开，区分同名结构 |

### Java SDK

官方 Java SDK 1.0.7725 的 459 个请求类对应 417 个去重方法。
其中 311 个与公开目录重合。其余 41 个公开接口依据官网详情生成。

本次核对使用的 JAR 文件及其 SHA-256 校验值如下。

```text
kuaishou-merchant-open-sdk-release_open_kwaishop_sdk-1.0.7725.jar
3ecb612b627f1e4f2aedcb8311c7b6aff84fc0ed559a67ffd1db1a1ec8b5da79
```

### PHP SDK

原 `kwaishop-php-sdk` 包含 330 个方法，其中 328 个出现在本次公开目录中。
共有 77 个方法的 HTTP 请求方式与公开文档不同。公开目录还包含 24 个原 PHP SDK 未覆盖的方法。
[从 PHP SDK 迁移](../README.md#从-php-sdk-迁移)

## Java 字段核对

311 个重合方法的 HTTP 方法和路径均匹配。文档中的 1,127 个顶层入参和 267 个顶层业务出参，
均可在对应 Java 类中找到同名同类型字段。`FileItem` 映射为 `Bytes`，
公共响应字段由 `types.Response` 统一处理。

脚本按文档字段单向比对。Java 独有字段、业务约束及应用权限需要单独核实。
[核对脚本](../cmd/sdkgen/verify_java.py)

### 嵌套结构差异

562 个嵌套结构中，512 个有同名 Java 类，另 50 个仅依据官方文档。
如有多个同名候选类，只要其中一个包含同名同类型字段就计为匹配。以下 7 处差异采用文档定义。
结构 ID 为 `302532` 的字段都属于 `StandardInfoForOpenApiDTO`。

| 结构 ID | 字段 | 官方文档 | Java 候选类 |
| --- | --- | --- | --- |
| 10639 | `OrderBaseInfo.endTime` | `Long` | 缺少字段 |
| 105306 | `OrderDetailBaseInfo.endTime` | `Long` | 缺少字段 |
| 302532 | `categoryPath` | `CategoryPath[]` | `List<CategoryPathDTO>` |
| 302532 | `keyProps` | `PropDTO[]` | 缺少字段 |
| 302532 | `spuProps` | `PropDTO[]` | 缺少字段 |
| 302532 | `standardImages` | `String[]` | `List<String>` |
| 302532 | `auditStatus` | `Long` | `Integer` |

## 协议核对

### 请求签名

Java `SignUtils` 生成了 6 个固定签名向量，覆盖空参数、中文、空格、加号和 `&`。
`MD5` 和 `HMAC_SHA256` 均通过验证。签名和传输使用同一份 `param` JSON 字符串，
表单编码在签名后执行。[签名测试](../client_test.go)

### OAuth 授权

Go SDK 按授权指南选择 HTTP 方法。

| 场景 | Go SDK 与官方指南 | Java SDK | 原 PHP SDK |
| --- | --- | --- | --- |
| 授权码换取令牌 | GET | GET | POST |
| 客户端凭证换取令牌 | GET | GET | POST |
| 刷新令牌 | POST | GET | POST |

### 文件上传

| 接口 | 方法 | multipart 顶层字段 |
| --- | --- | --- |
| `open.item.image.upload` | POST | `imgBytes` |
| `open.funds.subsidy.open.apply.invoice.file` | GET | `invoiceBytes` |

国补发票上传的官方详情和 Java SDK 均指定 GET。字段说明要求 multipart，
官方 cURL 示例则标注普通表单。SDK 使用带 multipart 请求体的 GET 请求。
本地测试已检查文件字段位置，真实网关的兼容性仍需联调。

### 消息与回调

Go SDK 可解密 Java `PlatformEventSecurityUtil.encode` 生成的批量密文，
并能识别业务消息与心跳。SPI 的字段和签名由接入方配置，`spi` 包适用于采用网关签名规则、
通过 `param` 传递 JSON 的表单回调。[消息测试](../message/message_test.go)

## 响应示例回放

352 个方法均经过模拟传输层，检查路径、HTTP 方法、字段序列化和上传文件位置。
其中 **343 个**有 `result=1` 的官方成功响应示例，均能通过对应的 Go 方法解码。
针对个别字段，解析器兼容单对象与数组、数字与字符串两种表示。
回放检查解码能力，业务字段的实际取值仍需应用联调确认。[目录测试](../catalog_test.go)

其余 9 个接口按以下原因排除在成功示例回放之外。

| 原因 | 接口 |
| --- | --- |
| 缺少 JSON 输出示例 | `open.item.category.prop.value.search` |
| 缺少 JSON 输出示例 | `open.item.main.pic.video.apply` |
| 缺少 JSON 输出示例 | `open.item.video.caption.edit` |
| 缺少 JSON 输出示例 | `open.distribution.activity.item.share.create` |
| 返回 `result=20042` | `open.item.saleprop.rule` |
| 缺少 `result` | `open.store.item.quality.refund.get` |
| 缺少 `result` | `open.virtual.eticket.remind` |
| 缺少 `result` | `open.invoice.funds.export.bill` |
| 缺少 `result` | `open.invoice.funds.list.month.bills` |

SDK 按公共响应协议检查 `result`。成功状态的 HTTP 响应缺少此字段时返回 `*kwaishop.DecodeError`。

## 官方资料

- [API 目录][ref1]
- [消息目录][ref2]
- [API 调用指南][ref3]
- [OAuth 授权][ref4]
- [返回码][ref5]
- [消息推送][ref6]
- [集成中心][ref7]

[ref1]: https://open.kwaixiaodian.com/rest/open/platform/doc/api/category/list
[ref2]: https://open.kwaixiaodian.com/rest/open/platform/doc/event/category/list
[ref3]: https://open.kwaixiaodian.com/zone/new/docs/dev?pageSign=8cca5d25ba0015e5045a7ebec6383b741614263875756
[ref4]: https://open.kwaixiaodian.com/zone/new/docs/dev?pageSign=e1d9e229332f4f233a04b44833a5dfe71614263940720
[ref5]: https://open.kwaixiaodian.com/zone/new/docs/dev?pageSign=5de448fecaddd4c58104e8aea442695b1614263998209
[ref6]: https://open.kwaixiaodian.com/zone/new/docs/dev?pageSign=120a69028f0e9ea69145644317ae8bcd1614263915925
[ref7]: https://open.kwaixiaodian.com/zone/new/docs/dev?pageSign=ed0a347be85ed2208982dee72e5298e31653894030045
