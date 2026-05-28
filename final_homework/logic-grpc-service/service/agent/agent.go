// logic-grpc-service/service/agent/agent.go
package agent

import (
	"context"
	"fmt"
	"log"

	"logic-grpc-service/service/agent/tools"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// ChatAgent 封装 Eino ReAct Agent，负责根据 HR 的自然语言提问自动选择工具查询数据
type ChatAgent struct {
	agent  *react.Agent
	skills []*Skill // 从 skills/ 目录加载的能力清单
}

// NewChatAgent 创建 ChatAgent 实例。
// apiKey / model / baseURL 从 config.yaml 的 LLM 配置段传入。
// skillsDir 为 skills/ 目录路径，其下每个子目录含一个 SKILL.md。
func NewChatAgent(ctx context.Context, apiKey, model, baseURL, skillsDir string) (*ChatAgent, error) {
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Model:   model,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化 ChatModel 失败: %w", err)
	}

	allTools := []tool.BaseTool{
		tools.NewQueryJobsTool(),
		tools.NewQueryCandidatesTool(),
		tools.NewEducationAnalysisTool(),
		tools.NewJobStatsTool(),
	}

	// 从 skills/ 目录加载 SKILL.md
	skills, err := LoadSkills(skillsDir)
	if err != nil {
		log.Printf("[Eino Agent] 警告：无法加载 skills 目录 (%s): %v，使用默认提示词", skillsDir, err)
		skills = nil
	} else {
		log.Printf("[Eino Agent] 已加载 %d 个 Skill", len(skills))
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: allTools,
		},
		MessageModifier: func(ctx context.Context, input []*schema.Message) []*schema.Message {
			hrID, _ := ctx.Value("hr_id").(int64)

			var prompt string
			if len(skills) > 0 {
				prompt = BuildSystemPrompt(skills, hrID)
			} else {
				prompt = fallbackPrompt(hrID)
			}

			res := make([]*schema.Message, 0, len(input)+1)
			res = append(res, schema.SystemMessage(prompt))
			res = append(res, input...)
			return res
		},
		MaxStep: 5,
	})
	if err != nil {
		return nil, fmt.Errorf("创建 ReAct Agent 失败: %w", err)
	}

	log.Println("[Eino Agent] 智能招聘 AI Agent 初始化成功")
	return &ChatAgent{agent: agent, skills: skills}, nil
}

// Chat 接收 HR 的自然语言提问，由 Agent 自动选择工具查询并返回回答
func (ca *ChatAgent) Chat(ctx context.Context, query string) (string, error) {
	messages := []*schema.Message{
		schema.UserMessage(query),
	}

	resp, err := ca.agent.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("Agent 处理失败: %w", err)
	}

	return resp.Content, nil
}

// fallbackPrompt 当 skills 目录不可用时的后备提示词
func fallbackPrompt(hrID int64) string {
	return fmt.Sprintf(
		`你是智能招聘系统的AI助手，当前HR的ID为 %d。

## Skill 路由规则
收到HR提问后，先根据意图匹配以下 Skill，再从对应 Skill 中选择合适的 Tool：

### Skill 1: 岗位分析
适用场景：查看岗位列表、岗位投递情况、在招/下线岗位
- query_jobs —— 查岗位及投递人数，参数 status(1=在招/0=已下线,可选)
- job_stats —— 全局招聘统计（岗位总数、投递总数、通过/拒绝/待处理数）

### Skill 2: 候选人筛选
适用场景：按条件查找候选人、查看特定岗位的投递者、筛选学历/学校
- query_candidates —— 按 education、school、job_id、app_status 筛选候选人

### Skill 3: 数据洞察
适用场景：学历分布统计、全局招聘数据、多维分析
- education_analysis —— 候选人学历分布（人数+百分比）
- job_stats —— 全局招聘统计（可与其他 Tool 组合调用）

## 工作流程
根据提问匹配合适的 Skill → 调用对应 Tool 查询 MySQL → 用中文总结数据，必要时列出人名和关键信息`, hrID)
}
