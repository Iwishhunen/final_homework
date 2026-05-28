// logic-grpc-service/service/agent/skill_loader.go
package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// SkillMeta SKILL.md 的 frontmatter
type SkillMeta struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Version     string   `yaml:"version"`
	Tags        []string `yaml:"tags"`
}

// Skill 一个完整的 Skill：元信息 + 正文
type Skill struct {
	Meta    SkillMeta
	Content string // Markdown 正文（不含 frontmatter）
	Path    string // SKILL.md 文件路径
}

// LoadSkills 扫描 skillsDir 下所有子目录，读取其中的 SKILL.md 文件
func LoadSkills(skillsDir string) ([]*Skill, error) {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return nil, fmt.Errorf("读取 skills 目录失败: %w", err)
	}

	var skills []*Skill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		mdPath := filepath.Join(skillsDir, entry.Name(), "SKILL.md")
		data, err := os.ReadFile(mdPath)
		if err != nil {
			continue // 跳过没有 SKILL.md 的目录
		}

		skill, err := parseSkillMD(data, mdPath)
		if err != nil {
			continue
		}
		skills = append(skills, skill)
	}

	sort.Slice(skills, func(i, j int) bool {
		return skills[i].Meta.Name < skills[j].Meta.Name
	})

	return skills, nil
}

// parseSkillMD 解析单个 SKILL.md，分离 frontmatter 和正文
func parseSkillMD(data []byte, path string) (*Skill, error) {
	text := string(data)

	// frontmatter 以 --- 开头和结尾
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("缺少 frontmatter")
	}

	idx := strings.Index(text[4:], "\n---\n")
	if idx < 0 {
		idx2 := strings.Index(text[4:], "\n---")
		if idx2 < 0 {
			return nil, fmt.Errorf("frontmatter 未闭合")
		}
		idx = idx2
	}
	idx += 4 // 回到原始索引

	fmText := text[4:idx]
	body := text[idx+5:]

	var meta SkillMeta
	if err := yaml.Unmarshal([]byte(fmText), &meta); err != nil {
		return nil, fmt.Errorf("解析 frontmatter 失败: %w", err)
	}

	return &Skill{Meta: meta, Content: body, Path: path}, nil
}

// BuildSystemPrompt 将 Skills 组装为 Agent 系统提示词
func BuildSystemPrompt(skills []*Skill, hrID int64) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("你是智能招聘系统的AI助手，当前HR的ID为 %d。\n\n", hrID))
	sb.WriteString("## Skill 路由规则\n")
	sb.WriteString("收到HR提问后，先根据意图匹配以下 Skill，再从对应 Skill 中选择合适的 Tool：\n\n")

	for _, skill := range skills {
		sb.WriteString(fmt.Sprintf("### %s\n", skill.Meta.Description))
		// 提取 Skill 正文中的关键部分（去掉概述和接口细节，保留场景描述）
		sb.WriteString(extractSkillPrompt(skill))
		sb.WriteString("\n")
	}

	sb.WriteString("## 工作流程\n")
	sb.WriteString("根据提问匹配合适的 Skill → 调用对应 Tool 查询 MySQL → 用中文总结数据，必要时列出人名和关键信息")
	return sb.String()
}

// extractSkillPrompt 从 SKILL.md 正文中提取对 AI 有用的提示
func extractSkillPrompt(skill *Skill) string {
	// 提取 "可用能力" 或 "可用接口" 之后的内容，作为工具描述
	// 如果正文不大（< 2000 字符），直接使用；否则截取关键部分
	if len(skill.Content) <= 2000 {
		return skill.Content
	}

	// 尝试提取关键段落
	lines := strings.Split(skill.Content, "\n")
	var result []string
	inSection := false
	for _, line := range lines {
		if strings.HasPrefix(line, "## 可用") || strings.HasPrefix(line, "## Skill 路由") {
			inSection = true
		}
		if inSection {
			result = append(result, line)
		}
	}
	if len(result) > 0 {
		return strings.Join(result, "\n")
	}

	// 回退：取前 2000 字符
	if len(skill.Content) > 2000 {
		return skill.Content[:2000]
	}
	return skill.Content
}
