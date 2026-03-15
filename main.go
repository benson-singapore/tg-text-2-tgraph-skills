package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	telegraphAPIURL = "https://api.telegra.ph"
	defaultAuthor   = "Claude Agent"
	requestTimeout  = 10 * time.Second
)

type ContentNode struct {
	Tag      string        `json:"tag,omitempty"`
	Children []interface{} `json:"children,omitempty"`
	Attrs    map[string]string `json:"attrs,omitempty"`
}

type PublishResult struct {
	Success bool        `json:"success"`
	Title   string      `json:"title,omitempty"`
	URL     string      `json:"url,omitempty"`
	Path    string      `json:"path,omitempty"`
	Error   string      `json:"error,omitempty"`
	Details interface{} `json:"details,omitempty"`
}

type AccountResponse struct {
	OK     bool `json:"ok"`
	Result struct {
		AccessToken string `json:"access_token"`
	} `json:"result"`
}

type PageResponse struct {
	OK     bool `json:"ok"`
	Result struct {
		Title string `json:"title"`
		URL   string `json:"url"`
		Path  string `json:"path"`
	} `json:"result"`
}

func processInlineFormatting(text string) []interface{} {
	if !strings.Contains(text, "**") && !strings.Contains(text, "*") && !strings.Contains(text, "[") {
		return []interface{}{text}
	}

	var result []interface{}
	lastEnd := 0

	// 定义格式化模式
	patterns := []struct {
		regex   *regexp.Regexp
		tagType string
	}{
		{regexp.MustCompile(`\*\*([^\*]+)\*\*`), "strong"},
		{regexp.MustCompile(`(?m)(?<!\*)\*([^\*]+)\*(?!\*)`), "em"},
		{regexp.MustCompile(`\[([^\]]+)\]\(([^\)]+)\)`), "link"},
	}

	// 收集所有匹配
	type match struct {
		start   int
		end     int
		tagType string
		groups  []string
	}
	var matches []match

	for _, p := range patterns {
		for _, m := range p.regex.FindAllStringSubmatchIndex(text, -1) {
			groups := make([]string, 0)
			for i := 2; i < len(m); i += 2 {
				if m[i] != -1 {
					groups = append(groups, text[m[i]:m[i+1]])
				}
			}
			matches = append(matches, match{
				start:   m[0],
				end:     m[1],
				tagType: p.tagType,
				groups:  groups,
			})
		}
	}

	// 按位置排序并去重
	if len(matches) == 0 {
		return []interface{}{text}
	}

	// 简化处理：使用第一个匹配
	for _, m := range matches {
		if m.start > lastEnd {
			result = append(result, text[lastEnd:m.start])
		}

		switch m.tagType {
		case "strong":
			if len(m.groups) > 0 {
				result = append(result, ContentNode{
					Tag:      "strong",
					Children: []interface{}{m.groups[0]},
				})
			}
		case "em":
			if len(m.groups) > 0 {
				result = append(result, ContentNode{
					Tag:      "em",
					Children: []interface{}{m.groups[0]},
				})
			}
		case "link":
			if len(m.groups) >= 2 {
				result = append(result, ContentNode{
					Tag:      "a",
					Children: []interface{}{m.groups[0]},
					Attrs:    map[string]string{"href": m.groups[1]},
				})
			}
		}
		lastEnd = m.end
	}

	if lastEnd < len(text) {
		result = append(result, text[lastEnd:])
	}

	if len(result) == 0 {
		return []interface{}{text}
	}
	return result
}

func markdownToTelegraph(markdownText string) []interface{} {
	lines := strings.Split(markdownText, "\n")
	var content []interface{}
	i := 0

	for i < len(lines) {
		line := lines[i]

		// 跳过空行
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}

		// 处理一级标题
		if strings.HasPrefix(line, "# ") {
			title := strings.TrimSpace(line[2:])
			content = append(content, ContentNode{
				Tag:      "h1",
				Children: []interface{}{title},
			})
			i++
		} else if strings.HasPrefix(line, "## ") {
			// 处理二级标题
			title := strings.TrimSpace(line[3:])
			content = append(content, ContentNode{
				Tag:      "h2",
				Children: []interface{}{title},
			})
			i++
		} else if strings.HasPrefix(line, "### ") {
			// 处理三级标题
			title := strings.TrimSpace(line[4:])
			content = append(content, ContentNode{
				Tag:      "h3",
				Children: []interface{}{title},
			})
			i++
		} else if strings.HasPrefix(line, "```") {
			// 处理代码块
			var codeLines []string
			i++
			for i < len(lines) && !strings.HasPrefix(lines[i], "```") {
				codeLines = append(codeLines, lines[i])
				i++
			}
			i++ // 跳过结束的 ```
			codeText := strings.TrimSpace(strings.Join(codeLines, "\n"))
			if codeText != "" {
				content = append(content, ContentNode{
					Tag:      "pre",
					Children: []interface{}{codeText},
				})
			}
		} else if strings.HasPrefix(strings.TrimSpace(line), "- ") {
			// 处理列表
			var listItems []interface{}
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "- ") {
				itemText := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), "- "))
				formattedItem := processInlineFormatting(itemText)
				listItems = append(listItems, ContentNode{
					Tag:      "li",
					Children: formattedItem,
				})
				i++
			}
			if len(listItems) > 0 {
				content = append(content, ContentNode{
					Tag:      "ul",
					Children: listItems,
				})
			}
		} else {
			// 处理普通段落
			var paragraphLines []string
			for i < len(lines) && strings.TrimSpace(lines[i]) != "" &&
				!strings.HasPrefix(lines[i], "#") &&
				!strings.HasPrefix(lines[i], "```") &&
				!strings.HasPrefix(strings.TrimSpace(lines[i]), "- ") {
				paragraphLines = append(paragraphLines, lines[i])
				i++
			}
			paragraphText := strings.TrimSpace(strings.Join(paragraphLines, "\n"))
			if paragraphText != "" {
				formattedChildren := processInlineFormatting(paragraphText)
				content = append(content, ContentNode{
					Tag:      "p",
					Children: formattedChildren,
				})
			}
		}
	}

	return content
}

func createTelegraphAccount(author string) (string, error) {
	client := &http.Client{Timeout: requestTimeout}

	payload := map[string]string{
		"short_name":  "claude_agent",
		"author_name": author,
	}

	jsonData, _ := json.Marshal(payload)
	resp, err := client.Post(
		telegraphAPIURL+"/createAccount",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var accountResp AccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&accountResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %v", err)
	}

	if !accountResp.OK {
		return "", fmt.Errorf("failed to create account")
	}

	return accountResp.Result.AccessToken, nil
}

func publishToTelegraph(title string, content []interface{}, author string) PublishResult {
	accessToken, err := createTelegraphAccount(author)
	if err != nil {
		return PublishResult{
			Success: false,
			Error:   err.Error(),
		}
	}

	client := &http.Client{Timeout: requestTimeout}

	payload := map[string]interface{}{
		"access_token":  accessToken,
		"title":         title,
		"author_name":   author,
		"content":       content,
		"return_content": true,
	}

	jsonData, _ := json.Marshal(payload)
	resp, err := client.Post(
		telegraphAPIURL+"/createPage",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return PublishResult{
			Success: false,
			Error:   fmt.Sprintf("request failed: %v", err),
		}
	}
	defer resp.Body.Close()

	var pageResp PageResponse
	if err := json.NewDecoder(resp.Body).Decode(&pageResp); err != nil {
		return PublishResult{
			Success: false,
			Error:   fmt.Sprintf("failed to decode response: %v", err),
		}
	}

	if !pageResp.OK {
		return PublishResult{
			Success: false,
			Error:   "failed to create page",
		}
	}

	return PublishResult{
		Success: true,
		Title:   pageResp.Result.Title,
		URL:     pageResp.Result.URL,
		Path:    pageResp.Result.Path,
	}
}

func publishMarkdown(title, markdownContent, author string) PublishResult {
	contentArray := markdownToTelegraph(markdownContent)
	return publishToTelegraph(title, contentArray, author)
}

func readInput(input string) (string, error) {
	// 尝试作为文件读取
	if data, err := os.ReadFile(input); err == nil {
		return string(data), nil
	}
	// 否则作为内容处理
	return input, nil
}

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: telegraph-publisher <title> <markdown_file_or_content>\n")
		os.Exit(1)
	}

	title := args[0]
	contentInput := args[1]

	content, err := readInput(contentInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	result := publishMarkdown(title, content, defaultAuthor)

	// 输出 JSON 结果
	jsonOutput, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(jsonOutput))

	if !result.Success {
		os.Exit(1)
	}
}
