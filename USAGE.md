# 使用说明

## 快速开始

将 `dist/tg-text-2-tgraph-skills.skill` 文件复制到你的项目的 `.claude/skills/` 目录即可。

### 步骤

1. 复制 skill 文件到目标项目：
```bash
cp dist/tg-text-2-tgraph-skills.skill /path/to/your/project/.claude/skills/
```

2. 在目标项目的 `.claude/settings.local.json` 中添加配置：
```json
{
  "enabledPlugins": {
    "tg-text-2-tgraph-skills@local-skills": true
  },
  "extraKnownMarketplaces": {
    "local-skills": {
      "source": {
        "source": "directory",
        "path": ".claude/skills"
      }
    }
  }
}
```

3. 在 Claude Code 中打开项目，skill 会自动加载

## 功能

- 将 Markdown 内容发布到 Telegra.ph
- 支持标题、粗体、斜体、链接、列表、代码块
- 返回文章链接和标题

## 支持平台

- macOS (Intel/ARM)
- Linux (x86_64/ARM64)
- Windows (x86_64)

更多信息见 `SKILL.md`
