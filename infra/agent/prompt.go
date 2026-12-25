package agent

func DefaultResearchPrompt() string {
	return `请调研近期由大型科技企业或其产品线发布的黑客松、AI 挑战赛、开发者大赛和类似创新赛事。

请优先关注字节跳动、阿里巴巴、腾讯、华为、百度、京东、美团、小米及其产品线，也可以包含其他大型科技企业。优先选择最近发布、当前正在报名或即将开始的赛事，最多返回 8 个你能确认的赛事。

执行要求：
- 只使用 WebSearch 和 WebFetch 查找信息，不要读取本地文件，不要执行命令。
- 最多进行 3 轮搜索或页面抓取。信息已经足够时立即停止并输出结果。
- 优先使用官方赛事页面和官方公告。无法确认的字段使用 null 或 unknown，不要编造信息。
- 最终只返回 JSON 数组，不要使用 Markdown 代码块、来源说明或其他解释文字。

字段格式必须是：
[
  {
    "title": "赛事名称",
    "organizer": "直接主办方",
    "company": "关联企业",
    "summary": "一到三句话的赛事简介",
    "competition_type": "hackathon | ai_challenge | developer_contest | innovation_competition | other",
    "status": "announced | registration_open | submission_open | finished | unknown",
    "registration_deadline": "YYYY-MM-DD 或 null",
    "submission_deadline": "YYYY-MM-DD 或 null",
    "official_url": "官方赛事页面或 null",
    "source_url": "实际参考页面",
    "confidence": 0.0
  }
]`
}
