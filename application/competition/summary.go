package competition

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	domain "competition-aggregation/domain/competition"
	"competition-aggregation/domain/competition/repository"
	"competition-aggregation/infra/agent"
)

type SummaryService struct {
	repo   repository.Repository
	runner agent.PromptRunner
}

func NewSummaryService(repo repository.Repository, runner agent.PromptRunner) *SummaryService {
	return &SummaryService{repo: repo, runner: runner}
}

func (s *SummaryService) GenerateByID(ctx context.Context, id string) error {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	return s.Generate(ctx, item)
}

func (s *SummaryService) Generate(ctx context.Context, item domain.Competition) error {
	if s == nil || s.runner == nil || strings.TrimSpace(item.Summary) == "" {
		return nil
	}
	raw, err := s.runner.RunPrompt(ctx, summaryPrompt(item.Title, item.Summary))
	if err != nil {
		return err
	}
	var result struct {
		SummaryShort string `json:"summary_short"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("parse summary result: %w", err)
	}
	summary := trimSummary(result.SummaryShort)
	if summary == "" {
		return fmt.Errorf("summary result is empty")
	}
	return s.repo.UpdateSummaryShort(ctx, item.ID, summary)
}

func summaryPrompt(title, summary string) string {
	return fmt.Sprintf(`请把下面这场赛事的简介压缩成一行中文短摘要。

严格要求：
- 只返回 JSON，不要 Markdown 或解释文字
- JSON 格式必须是 {"summary_short":"..."}
- 最多 24 个中文字符
- 只保留赛事方向和核心亮点
- 不重复赛事标题，不写主办方、时间、奖金和报名要求
- 不添加原文没有的信息
- 不换行

赛事标题：%s
完整简介：%s`, title, summary)
}

func trimSummary(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.Trim(value, " \t\r\n\"'")
	if utf8.RuneCountInString(value) <= 24 {
		return value
	}
	runes := []rune(value)
	return strings.TrimSpace(string(runes[:24]))
}
