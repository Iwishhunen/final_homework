// logic-grpc-service/service/resume_parser.go
package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"strings"

	"logic-grpc-service/pb"
	"logic-grpc-service/utils"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
	"github.com/ledongthuc/pdf"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ParseResume 解析简历文件，提取结构化字段
func (s *UserServiceImpl) ParseResume(ctx context.Context, req *pb.ParseResumeRequest) (*pb.ParseResumeResponse, error) {
	if req.FileContent == "" {
		return nil, status.Errorf(codes.InvalidArgument, "文件内容不能为空")
	}

	fileBytes, err := base64.StdEncoding.DecodeString(req.FileContent)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "文件内容解码失败: %v", err)
	}
	if err := validateMagicBytes(req.FileName, fileBytes); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}

	text, err := extractText(req.FileName, fileBytes)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "提取文本失败: %v", err)
	}
	if strings.TrimSpace(text) == "" {
		return nil, status.Errorf(codes.InvalidArgument, "无法从文件中提取文本内容，请确认文件为 DOCX 或 PDF 格式")
	}

	if len(text) > 4000 {
		text = text[:4000]
	}

	fields, err := callDeepSeekParse(ctx, text)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "AI 解析失败: %v", err)
	}

	return fields, nil
}

func extractText(fileName string, data []byte) (string, error) {
	lower := strings.ToLower(fileName)

	if strings.HasSuffix(lower, ".docx") {
		text, err := extractDocxText(data)
		if err == nil && strings.TrimSpace(text) != "" {
			return text, nil
		}
		text = extractDocxFallback(data)
		if strings.TrimSpace(text) != "" {
			return text, nil
		}
		return "", fmt.Errorf("无法从 DOCX 文件中提取文本")
	}
	if strings.HasSuffix(lower, ".txt") {
		return string(data), nil
	}
	if strings.HasSuffix(lower, ".pdf") {
		text := extractPdfText(data)
		if strings.TrimSpace(text) != "" {
			return text, nil
		}
		return "", fmt.Errorf("无法从 PDF 文件中提取文本，请使用 DOCX 格式")
	}

	// 未知格式：先尝试 PDF，再尝试纯文本
	text := extractPdfText(data)
	if strings.TrimSpace(text) != "" {
		return text, nil
	}
	return "", fmt.Errorf("无法识别该文件格式，请使用 DOCX 或 PDF 格式")
}

// ---------- DOCX 文本提取 ----------

func extractDocxText(data []byte) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("无法打开 DOCX 文件: %w", err)
	}

	for _, f := range reader.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			defer rc.Close()
			docBytes, _ := io.ReadAll(rc)
			return parseDocxXML(docBytes), nil
		}
	}
	return "", fmt.Errorf("DOCX 文件中未找到 document.xml")
}

func parseDocxXML(data []byte) string {
	re := regexp.MustCompile(`<w:t[^>]*>([^<]*)</w:t>`)
	matches := re.FindAllSubmatch(data, -1)
	if len(matches) == 0 {
		re = regexp.MustCompile(`<t[^>]*>([^<]*)</t>`)
		matches = re.FindAllSubmatch(data, -1)
	}

	var result strings.Builder
	for _, m := range matches {
		if len(m) > 1 && strings.TrimSpace(string(m[1])) != "" {
			result.Write(m[1])
			result.WriteByte('\n')
		}
	}
	return strings.TrimSpace(result.String())
}

func extractDocxFallback(data []byte) string {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ""
	}
	for _, f := range reader.File {
		if strings.HasSuffix(f.Name, ".xml") {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			docBytes, _ := io.ReadAll(rc)
			rc.Close()
			if text := parseDocxXML(docBytes); strings.TrimSpace(text) != "" {
				return text
			}
		}
	}
	return ""
}

// ---------- PDF 文本提取（使用 ledongthuc/pdf 库） ----------

func extractPdfText(data []byte) string {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return ""
	}

	var buf bytes.Buffer
	b, err := reader.GetPlainText()
	if err != nil {
		return ""
	}
	buf.ReadFrom(b)

	return strings.TrimSpace(buf.String())
}

// ---------- DeepSeek AI 解析 ----------

func callDeepSeekParse(ctx context.Context, resumeText string) (*pb.ParseResumeResponse, error) {
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL: utils.AppConfig.LLM.BaseURL,
		APIKey:  utils.AppConfig.LLM.APIKey,
		Model:   utils.AppConfig.LLM.Model,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化 AI 模型失败: %w", err)
	}

	prompt := fmt.Sprintf(`你是一个简历解析助手。请从以下简历文本中提取关键信息，只返回 JSON，不要任何其他内容。

JSON 格式：
{
  "full_name": "姓名",
  "phone": "手机号",
  "education": "最高学历（博士/硕士/本科/大专/高中）",
  "school": "毕业院校全称",
  "experience": "工作/项目经历摘要",
  "skills": "核心技能标签，逗号分隔"
}

规则：
- 如果某个字段找不到，填空字符串 ""
- phone 只提取手机号（11位），不要座机
- education 只返回：博士、硕士、本科、大专、高中 之一
- skills 提取技术栈、工具、语言等，逗号分隔
- experience 摘要不超过 200 字

简历文本：
%s`, resumeText)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个精准的简历解析助手，只返回 JSON，不返回其他内容。"),
		schema.UserMessage(prompt),
	}

	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("大模型调用失败: %w", err)
	}

	jsonStr := strings.TrimSpace(resp.Content)
	jsonStr = strings.TrimPrefix(jsonStr, "```json")
	jsonStr = strings.TrimPrefix(jsonStr, "```")
	jsonStr = strings.TrimSuffix(jsonStr, "```")
	jsonStr = strings.TrimSpace(jsonStr)

	return parseSimpleJSON(jsonStr), nil
}

func parseSimpleJSON(jsonStr string) *pb.ParseResumeResponse {
	res := &pb.ParseResumeResponse{}
	fields := map[string]*string{
		"full_name":  &res.FullName,
		"phone":      &res.Phone,
		"education":  &res.Education,
		"school":     &res.School,
		"experience": &res.Experience,
		"skills":     &res.Skills,
	}

	for key, target := range fields {
		*target = extractJSONValue(jsonStr, key)
	}
	return res
}

func extractJSONValue(json, key string) string {
	search := `"` + key + `"`
	idx := strings.Index(json, search)
	if idx == -1 {
		return ""
	}

	rest := json[idx+len(search):]
	colonIdx := strings.Index(rest, ":")
	if colonIdx == -1 {
		return ""
	}
	rest = rest[colonIdx+1:]
	rest = strings.TrimSpace(rest)

	if strings.HasPrefix(rest, `"`) {
		rest = rest[1:]
		endIdx := strings.Index(rest, `"`)
		if endIdx == -1 {
			return rest
		}
		val := rest[:endIdx]
		val = strings.ReplaceAll(val, `\"`, `"`)
		val = strings.ReplaceAll(val, `\\`, `\`)
		val = strings.ReplaceAll(val, `\n`, "\n")
		return val
	}

	return ""
}

// validateMagicBytes 校验文件魔数（文件头），拦截伪装后缀的非法文件
func validateMagicBytes(fileName string, data []byte) error {
	if len(data) < 8 {
		return fmt.Errorf("文件内容过短，无法校验")
	}

	lower := strings.ToLower(fileName)
	dotIdx := strings.LastIndex(lower, ".")
	if dotIdx == -1 {
		return fmt.Errorf("无法识别文件后缀")
	}
	ext := lower[dotIdx:]

	switch ext {
	case ".pdf":
		if string(data[:4]) != "%PDF" {
			return fmt.Errorf("文件头校验失败：该文件不是有效的 PDF 格式")
		}
	case ".docx":
		if string(data[:2]) != "PK" {
			return fmt.Errorf("文件头校验失败：该文件不是有效的 DOCX 格式")
		}
	case ".doc":
		if data[0] != 0xD0 || data[1] != 0xCF || data[2] != 0x11 || data[3] != 0xE0 {
			return fmt.Errorf("文件头校验失败：该文件不是有效的 DOC 格式")
		}
	}

	// 二次校验：后缀与实际魔数不符
	if ext != ".pdf" && len(data) >= 4 && string(data[:4]) == "%PDF" {
		return fmt.Errorf("文件名后缀与文件实际格式不符（文件为 PDF，但后缀为 %s）", ext)
	}
	if ext != ".docx" && len(data) >= 2 && string(data[:2]) == "PK" {
		return fmt.Errorf("文件名后缀与文件实际格式不符（文件为 DOCX/ZIP，但后缀为 %s）", ext)
	}

	return nil
}
