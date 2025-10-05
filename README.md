# Douban Top250 Crawler

一个使用 Go 编写的命令行工具，用于爬取豆瓣电影 Top250 的完整电影信息。默认将结果打印到标准输出，也可以写入文件并支持 JSON 或富文本格式。

## 功能特性

- 遵守分页规则，依次抓取 10 页直至收集到全部 250 部电影
- 支持抓取并汇总电影详情页，含导演、主演、地区、类型、简介、评分等字段
- 自定义列表页与详情页的抓取间隔，默认对 Douban 友好
- 自定义输出格式：`text`（默认）或结构化 `json`
- 输出位置可选：标准输出或指定文件路径

## 环境要求

- Go 1.22+
- 访问豆瓣网站所需的网络环境

## 快速开始

```bash
# 克隆代码后，拉取依赖并运行
cd doubantop200
go mod tidy
go run ./cmd/doubantop200
```

### 命令行参数

| 参数 | 默认值 | 说明 |
| ---- | ------ | ---- |
| `-output` | `stdout` | 输出位置，支持 `stdout` 或任意文件路径 |
| `-format` | `text` | 输出格式，支持 `text` 与 `json` |
| `-interval` | `2s` | 每页抓取之间的延迟，建议保持在 2 秒或以上 |
| `-detail-interval` | `500ms` | 抓取电影详情页的间隔，值越大越保守 |
| `-skip-detail` | `false` | 是否跳过详情页抓取，仅返回基础信息 |

示例：将结果以 JSON 形式写入 `top250.json`

```bash
go run ./cmd/doubantop200 -format json -output top250.json
```

如需快速调试，可跳过详情页：

```bash
go run ./cmd/doubantop200 -skip-detail
```

## 测试

```bash
go test ./...
```

## 注意事项

- 豆瓣可能会限制频繁或异常的访问，请合理设置抓取间隔。
- 部分网络环境可能无法直接访问豆瓣，请自行配置代理。
- 本项目仅供学习交流，请遵守豆瓣的使用条款。
