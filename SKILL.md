---
name: tg-text-2-tgraph-skills
description: 当 Agent 返回的内容超过 2000 字符时，将长内容转换为 Telegraph 格式并发布到 Telegra.ph，返回文章标题和链接。使用编译的 Go 二进制文件，无需任何依赖环境，跨平台支持。
---

# Telegra.ph 长文本发布技能

## 功能概述

此技能用于处理超过 2000 字符的长内容。当 Agent 需要返回大量文本时，此技能会：

1. 将 Markdown 内容转换为 Telegraph API 格式
2. 发布到 Telegra.ph 平台
3. 返回文章标题和可访问的链接

## 何时使用

- Agent 返回的内容超过 2000 字符
- 需要创建可分享的文章链接
- 希望提供更好的内容预览体验

## 工作流程

### 基本步骤

1. **检查内容长度** - 判断内容是否超过 2000 字符
2. **转换为 Telegraph 格式** - 将 Markdown 转换为 Telegraph API 格式
3. **发布到 Telegra.ph** - 调用 API 创建页面
4. **返回结果** - 格式化返回标题和链接

### 返回格式

```
{
  "success": true,
  "title": "文章标题",
  "url": "https://telegra.ph/文章标题-03-15",
  "path": "文章标题-03-15"
}
```

## 技术细节

### 编译的二进制文件

此技能已编译为多平台可执行二进制文件，无需任何依赖：

- **macOS (Intel)**: `bin/telegraph-publisher-darwin-amd64`
- **macOS (Apple Silicon)**: `bin/telegraph-publisher-darwin-arm64`
- **Linux (x86_64)**: `bin/telegraph-publisher-linux-amd64`
- **Linux (ARM64)**: `bin/telegraph-publisher-linux-arm64`
- **Windows (x86_64)**: `bin/telegraph-publisher-windows-amd64.exe`

### Telegra.ph API

- **基础 URL**: `https://api.telegra.ph`
- **主要端点**:
  - `POST /createAccount` - 创建临时账户
  - `POST /createPage` - 创建页面

### 参数说明

- **标题**: 文章的标题
- **内容**: Markdown 格式的文章内容
- **作者**: 默认为 "Claude Agent"

### 支持的 Markdown 格式

- 标题: `# H1`, `## H2`, `### H3`
- 粗体: `**text**`
- 斜体: `*text*`
- 链接: `[text](url)`
- 列表: `- item`
- 代码块: ` ```code``` `

## 使用示例

### 命令行调用

```bash
# 使用 Markdown 内容
./bin/telegraph-publisher-darwin-arm64 "文章标题" "# 标题\n\n这是**粗体**文本。"

# 使用文件
./bin/telegraph-publisher-darwin-arm64 "文章标题" "article.md"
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

## 注意事项

- 每次调用会创建一个新的临时 Telegra.ph 账户
- 发布的内容是公开的，任何人都可以访问
- 建议在内容超过 2000 字符时使用此技能
- 二进制文件已包含所有依赖，可直接运行

## 故障排除

### 连接失败

如果无法连接到 Telegra.ph API，请检查：
- 网络连接是否正常
- API 端点是否可访问
- 请求超时设置（默认 10 秒）

### 页面创建失败

如果页面创建失败，检查：
- 标题是否为空
- Markdown 内容格式是否正确
- 账户创建是否成功

## 相关资源

- 源代码: `main.go`
- 编译二进制: `bin/`
- Telegra.ph 官网: https://telegra.ph

