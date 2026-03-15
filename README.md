# Telegraph Publisher - Go 版本

将 Markdown 内容发布到 Telegra.ph 的编译二进制工具。

## 快速开始

### 选择合适的二进制

根据你的操作系统选择对应的二进制文件：

| 操作系统 | 架构 | 文件名 |
|---------|------|--------|
| macOS | Intel (x86_64) | `telegraph-publisher-darwin-amd64` |
| macOS | Apple Silicon (ARM64) | `telegraph-publisher-darwin-arm64` |
| Linux | x86_64 | `telegraph-publisher-linux-amd64` |
| Linux | ARM64 | `telegraph-publisher-linux-arm64` |
| Windows | x86_64 | `telegraph-publisher-windows-amd64.exe` |

### 使用方法

```bash
# 使用 Markdown 内容直接发布
./telegraph-publisher-darwin-arm64 "文章标题" "# 标题\n\n这是**粗体**文本。"

# 从文件发布
./telegraph-publisher-darwin-arm64 "文章标题" "article.md"
```

### 输出示例

```json
{
  "success": true,
  "title": "文章标题",
  "url": "https://telegra.ph/文章标题-03-15",
  "path": "文章标题-03-15"
}
```

## 支持的 Markdown 格式

- **标题**: `# H1`, `## H2`, `### H3`
- **粗体**: `**text**`
- **斜体**: `*text*`
- **链接**: `[text](url)`
- **列表**: `- item`
- **代码块**: ` ```code``` `

## 特点

✅ **无依赖** - 编译为单个二进制文件，无需任何运行时环境
✅ **跨平台** - 支持 macOS、Linux、Windows
✅ **快速** - Go 编译的二进制性能优秀
✅ **易用** - 简单的命令行接口

## 示例

### 发布简单文章

```bash
./telegraph-publisher-darwin-arm64 "我的第一篇文章" "# 欢迎\n\n这是我的第一篇文章。"
```

### 发布文件内容

```bash
./telegraph-publisher-darwin-arm64 "技术分享" "article.md"
```

### 在脚本中使用

```bash
#!/bin/bash
TITLE="自动生成的报告"
CONTENT=$(cat << 'EOF'
# 报告标题

## 概述
这是一份自动生成的报告。

## 数据
- 项目 1
- 项目 2
- 项目 3
EOF
)

./telegraph-publisher-darwin-arm64 "$TITLE" "$CONTENT"
```

## 注意事项

- 每次调用会创建一个新的临时 Telegra.ph 账户
- 发布的内容是公开的，任何人都可以访问
- 需要网络连接才能发布
- 请求超时设置为 10 秒

## 故障排除

### 权限错误

如果遇到权限错误，请给予执行权限：

```bash
chmod +x telegraph-publisher-darwin-arm64
```

### 连接失败

检查网络连接和 Telegra.ph API 是否可访问：

```bash
curl https://api.telegra.ph/createAccount
```

## 源代码

源代码位于 `main.go`，可以自行编译：

```bash
go build -o telegraph-publisher main.go
```

## 许可证

MIT
