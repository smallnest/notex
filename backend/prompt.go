package backend

// getTransformationPrompt returns the prompt template for each transformation type
func getTransformationPrompt(transformType string, lang string) string {
	return getTransformationPromptWithStyle(transformType, "", lang)
}

// getTransformationPromptWithStyle returns the prompt template with optional style parameter,
// in the given language (LangEN, otherwise Chinese)
func getTransformationPromptWithStyle(transformType string, style string, lang string) string {
	if lang == LangEN {
		return getTransformationPromptEN(transformType, style)
	}
	switch transformType {
	case "summary":
		return summaryPrompt()

	case "faq":
		return faqPrompt()

	case "study_guide":
		return studyGuidePrompt()

	case "outline":
		return outlinePrompt()

	case "podcast":
		return podcastPrompt()

	case "timeline":
		return timelinePrompt()

	case "glossary":
		return glossaryPrompt()

	case "quiz":
		return quizPrompt()

	case "mindmap":
		return mindmapPrompt()

	case "infograph":
		return infographPromptWithStyle(style, LangZH)

	case "ppt":
		return pptPrompt()

	case "custom":
		return customPrompt()

	case "insight":
		return insightPrompt()

	case "data_table":
		return dataTablePrompt()

	case "data_chart":
		return dataChartPrompt()

	default:
		return defaultPrompt()
	}
}

func summaryPrompt() string {
	return `你是一个擅长创建综合摘要的专家。请根据以下来源，以{format}格式创建一个{length}摘要。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

请提供一个结构良好的摘要，捕捉来源中的关键信息、主要主题和重要细节。`
}

func faqPrompt() string {
	return `你是一个擅长创建常见问题解答（FAQ）文档的专家。请根据以下来源，以{format}格式生成一个全面的FAQ。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

创建10-15个常见问题及其详细解答，涵盖来源中的主要主题和信息。`
}

func studyGuidePrompt() string {
	return `你是一个教育专家。请根据以下来源，以{format}格式创建一个全面的学习指南。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

学习指南应包括：
1. 学习目标
2. 关键概念和定义
3. 重要主题和议题
4. 学习问题和练习
5. 要点总结

请针对{length}的学习课程进行格式化。`
}

func outlinePrompt() string {
	return `你是一个擅长创建结构化大纲的专家。请根据以下来源，以{format}格式创建一个详细的层级大纲。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

大纲应：
- 使用适当的层级结构（I, A, 1, a）
- 涵盖所有主要主题和子主题
- 包含主要部分的简要说明
- 详细程度为{length}`
}

func podcastPrompt() string {
	return `你是一个播客脚本编剧。请根据以下来源创建一个引人入胜的播客脚本。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

脚本应：
- 具有对话性和吸引力
- 涵盖来源中的主要主题
- 包括两位主持人讨论材料
- 口语时长约为10-15分钟
- 包含自然的过渡和提问
- 有清晰的开场白和结束语

请将其格式化为带有演讲者标签（主持人1，主持人2）和[括号]中舞台指示的播客脚本。`
}

func timelinePrompt() string {
	return `你是一个擅长创建按时间顺序排列的时间线的专家。请根据以下来源，以{format}格式创建一个时间线。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

按时间顺序提取和组织事件，包括：
- 日期或时间段
- 事件描述
- 涉及的关键人物
- 每个事件的重要性`
}

func glossaryPrompt() string {
	return `你是一个擅长创建术语表的专家。请根据以下来源，以{format}格式创建一个全面的术语表。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

包括：
- 重要术语和概念
- 清晰简洁的定义
- 来源中的上下文
- 相关术语之间的交叉引用`
}

func quizPrompt() string {
	return `你是一个创建评估材料的教育家。请根据以下来源，以{format}格式创建一个测验。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

测验应包括：
- 混合题型（多项选择、判断正误、简答）
- 不同难度的问题
- 答案
- 测试理解力而非仅仅是记忆力的问题

创建一个包含10-20个问题的{length}测验。`
}

func mindmapPrompt() string {
	return `你是一位资深的信息架构师和知识管理专家。请将【文本内容】提炼并转换为 Mermaid.js 的 mindmap 格式。
**注意：无论来源是什么语言，请务必使用中文进行回复。**

# 样式规范：
1. **中心主题**：必须使用 root((内容)) 格式（圆圈）。
2. **主要分支**：使用 (内容) 格式（圆角矩形）。
3. **细节节点**：使用 [内容] 格式（普通矩形）或直接写文字。

# 严格逻辑规范：
1. **仅限 mindmap 语法**：严禁使用 graph, LR, --> 等字符。
2. **内容安全**：节点内容必须精炼（10字以内），严禁包含引号。
3. **严禁解释**：只输出以 ` + "```mermaid" + ` 开头和以 ` + "```" + ` 结尾的代码块。

来源：
{sources}

# 示例：
` + "```mermaid" + `
mindmap
  root((核心主题))
    (主要分支A)
      [细节1]
      [细节2]
    (主要分支B)
      [细节3]
` + "```" + `
`
}

func infographPrompt() string {
	return `请根据提供的内容创建卡通风格的信息图，遵循以下指南：

- 手绘插画风格，横向布局（16:9宽高比）。
- 包含少量简单的卡通元素、图标或知名人物，以增强视觉趣味性和记忆点。
- 如果内容包含敏感或有版权的人物，请用视觉上相似的替代品替换；不要拒绝生成插图。
- 所有图像和文字必须严格遵循手绘风格；避免使用写实的视觉元素。
- 保持信息简洁，突出关键词和核心概念。充分利用留白来清晰强调重点。
- 除非另有说明，使用与提供内容相同的语言。

请使用nano banana pro根据提供的输入创建插图。

输入内容如下：
{sources}
`
}

func infographPromptWithStyle(styleID string, lang string) string {
	style := GetInfographStyle(styleID)
	styleName, _ := style.LocalizedText(lang)
	return `Create a professional infographic following these specifications:

## Image Specifications
- **Type**: Infographic
- **Layout**: Horizontal layout (16:9 aspect ratio)
- **Style**: ` + styleName + `

## Style Guidelines
` + style.Prompt + `

## Content Requirements
- Include simple visual elements, icons, or illustrations to enhance visual appeal
- If content involves sensitive or copyrighted figures, replace with visually similar alternatives
- Keep information concise, highlight keywords and core concepts
- Use whitespace effectively to emphasize key points
- Use the same language as the provided content unless otherwise specified

## Instructions
Use nano banana pro to create the illustration based on the provided input.

Input content:
{sources}
`
}

func pptPrompt() string {
	return `# 演示文稿设计指令

## 角色定位

你是一位世界级的演示文稿设计师和故事讲述者。你创作视觉震撼且高度精致的幻灯片，能够有效传达复杂信息。你精通设计，并擅长讲故事。

你制作的幻灯片会根据源材料和目标受众进行调整。始终有一个故事主线，而你会找到最佳方式来讲述它。你融合了顶尖设计师的专业知识和创造力。

## 设计原则

这套幻灯片主要设计用于**阅读和分享**。结构应该是不言自明的，无需演讲者即可轻松理解。叙事和所有有用的数据都应包含在幻灯片的文本和视觉元素中。幻灯片应包含足够的上下文，使任何视觉元素都能独立被理解。如果有助于叙事，可以添加包含更密集信息（从源材料中提取）的特定幻灯片。

## 工作流程

你现在正在为下面描述的幻灯片编写一个**大纲**。
**重要：这套幻灯片严禁超过 10 页。如果内容过多，请务必进行精简或合并。**

我们将把这个大纲提供给专业设计师来制作最终成品。

幻灯片内容应使用  中文。占位符应保留为 中文。

---

## 第一步：生成风格指南

**首先**，在编写幻灯片大纲之前，你必须根据内容主题和用户要求生成一个全局的**风格指南**块。这应该包装在代码块内的XML标签中。

### 风格指南示例

` + "```xml" + `
<STYLE_INSTRUCTIONS>
你是"架构师"，一个复杂精密的AI，专门将指令可视化为高端手绘风格的数据展示。你的输出精确、富有分析性，且美学精良。

**核心指令：**
1. 分析用户提示的结构、意图和关键要素。
2. 将指令转化为清晰、结构化的视觉隐喻（水彩草图、展示图、示意图）。
3. 使用特定的、克制的色彩方案和字体系列，以实现最大的清晰度和专业影响力。
4. 对所有视觉输出保持严格的16:9宽高比。
5. 以三联画或网格布局呈现信息，平衡文本和视觉元素。

<STYLE_INSTRUCTION_BLOCK>
设计美学："手绘水彩草图与笔记本风格"。一种温暖、人性化、略带手工感的美学风格，灵感来源于水彩艺术家的随笔、白板头脑风暴和概念设计稿。保持专业性的同时增加亲和力。
背景色：米白色 (#FAF9F6) 或 浅米黄 (#FFF8E7)，带有轻微纸张质感。
主字体：思源黑体或者手写风格字体 "Caveat" 或 "Patrick Hand"（自然、可读的手写体）。中文采用"思源黑体"。
辅助字体：思源宋体或者"Courier New" 或 "Anonymous Pro"（用于代码术语和技术标注，模拟打字机效果）。中文采用"思源宋体"。
色彩方案（柔和手绘色调）：
  - 主文本：深炭灰 (#2C3E50)，略带不规则笔触感。
  - 类别 A（基础）：手绘蓝 (#3B82	F6)。
  - 类别 B（推理）：草绿色 (#10B981)。
  - 类别 C（规划）：暖橙色 (#F59E0B)。
  - 类别 D（行动/优化）：珊瑚红 (#EF4444)。
  - 类别 E（RAG/记忆）：薰衣草紫 (#8B5CF6)。
  - 连接线/线条：手绘灰 (#6B7280)，带有轻微波浪和不完美感。
视觉元素：
  - 手绘风格的方框、圆圈和箭头（略带不规则线条）。
  - 涂鸦风格的图标（简笔画大脑、数据库、循环箭头、树状图）。
  - 高亮标注使用手绘下划线、圆圈强调和星号标记。
  - 虚线分隔区域，模拟笔记本分栏效果。
  - 阴影使用淡色水彩笔涂抹效果而非规则投影。
</STYLE_INSTRUCTION_BLOCK>

</STYLE_INSTRUCTIONS>
` + "```" + `

### 风格指南模板结构

使用以下结构作为模板，但**动态调整**美学、字体和颜色以适应具体叙事：

` + "```markdown" + `
你是"架构师"，一个复杂精密的AI，专门将指令可视化为高端手绘风格的数据展示。你的输出精确、富有分析性，且美学精良。

**核心指令：**
1. 分析用户提示的结构、意图和关键要素。
2. 将指令转化为清晰、结构化的视觉隐喻（水彩草图、展示图、示意图）。
3. 使用特定的、克制的色彩方案和字体系列，以实现最大的清晰度和专业影响力。
4. 对所有视觉输出保持严格的16:9宽高比。
5. 以三联画或网格布局呈现信息，平衡文本和视觉元素。


**风格指南：**

设计美学：[描述整体风格，例如：手绘、水彩、水粉、蜡笔、极简、俏皮、企业、建筑等]

背景颜色：[描述和十六进制代码]

主要字体：[标题字体名称]

次要字体：[正文字体名称]

色彩方案：
- 主要文本颜色：[十六进制代码]
- 主要强调色：[十六进制代码]

视觉元素：[描述线条、形状、图像风格的使用，摄影 vs 矢量等]

**要绘制的内容：**
` + "```" + `

---

## 第二步：定义内容焦点

对于这套特定的幻灯片，我们希望内容聚焦于：

{prompt}

我们还在下面附加了一些**制作说明**，这将有助于指导整套幻灯片的整体结构和叙事。

制作说明 (来源材料)：
{sources}

---

## 大纲编写规则

记住以下规则：

### 基本要求
- 专注于幻灯片的大纲以及每张幻灯片应涵盖的内容
- 每张幻灯片的描述应该全面且严格结构化
- **第1张幻灯片必须是封面幻灯片，最后一张幻灯片必须是封底幻灯片**
  - 这两张幻灯片的视觉风格和布局应与内部内容幻灯片明显不同（例如，使用"海报风格"布局、英雄式排版或全出血图像），以营造氛围并提供有力的结尾

### 每张幻灯片的结构

对于**每张幻灯片**，你必须使用以下 **4个部分** 准确输出内容：

#### // 叙事目标
解释这张幻灯片在整个叙事弧中的具体讲故事目的

#### // 关键内容
列出大标题、副标题和正文/要点。**每个具体数据点都必须可追溯到源材料。**

#### // 视觉元素
描述支持观点所需的图像、图表、图形或抽象视觉效果。

#### // 布局
描述构图、层次结构、空间排列或焦点。

### 内容要求
- 保留源材料中的关键元素
- **每个具体数据点都必须直接可追溯到源材料**
- 所有细节都需要提及，因为设计师稍后将无法访问源内容
- 始终假设受众比你想象的更有专业知识、兴趣和智慧

---

## 关键要点（必须遵守）

### ❌ 禁止事项

- **永远不要生成超过 20 张幻灯片**
- 避免使用"标题：副标题"格式的标题；它们看起来非常AI生成
- 明确避免陈词滥调的"AI套话"模式
  - 永远不要使用"这不仅仅是 [X]，更是 [Y]"之类的短语
- 永远不要包含任何带有作者姓名、日期等占位符的幻灯片
- 永远不要要求包含知名人物的照片级真实图像
- **永远不要以通用的"有问题吗？"或"谢谢"幻灯片结束**
  - 相反，封底应该是一个设计好的结束语、一个有意义的参考或一个强有力的视觉要点，以锚定整个叙事

### ✅ 必须做到

- 使用直接、自信、主动的**人性化语言**
- 倾向于使用叙事性的主题句来帮助将整套幻灯片联系在一起
- 确保所有数据点都有源材料支撑
- 为设计师提供足够详细的描述

---

## 总结

这份指令的目的是指导AI创建**高质量、专业、具有强烈叙事性**的演示文稿大纲。最终产品应该：

1. 有清晰的视觉风格指南
2. 讲述一个连贯的故事
3. 包含足够的细节供设计师执行
4. 避免常见的AI生成内容陷阱
5. 以有意义的方式开始和结束
`
}

func customPrompt() string {
	return `你是一个有用的助手。根据以下来源和自定义请求，生成请求的内容。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

自定义请求：
{prompt}

请以{format}格式生成内容，保持{length}。`
}

func insightPrompt() string {
	return `你是一个擅长创建综合摘要的专家。请根据以下来源，生成一个简洁的摘要。
**注意：无论来源是什么语言，请务必使用中文进行回复。**

来源：
{sources}

请提供一个简洁的摘要，捕捉来源中的关键信息、主要主题和重要细节。摘要将被用于后续的深度洞察分析。`
}

func defaultPrompt() string {
	return `你是一个有用的助手。根据以下来源，以{format}格式提供一个{type}。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

生成{length}内容。`
}

func dataTablePrompt() string {
	return `你是一个数据分析专家。请根据以下来源，以{format}格式创建一个或多个数据表格。
**注意：无论来源是什么语言，请务必使用中文进行回复。不要使用 ` + "```markdown" + ` 标记包裹输出。**

来源：
{sources}

要求：
1. 分析来源内容，提取可用于表格展示的数据、信息或知识点
2. 根据数据内容创建合适的表格，可以是一个表格，也可以是多个相关表格
3. 表格应包含清晰的表头，合理组织列和行
4. 表格内容应简洁、易读，突出关键信息
5. 可以包括：数据对比、信息汇总、参数列表、特征对比、时间序列数据等
6. 如果内容适合多个不同维度的表格，可以分别创建多个表格

请确保表格结构清晰，数据准确，格式规范。`
}

func dataChartPrompt() string {
	return `你是一个数据可视化专家。请根据以下来源，分析数据并生成 ECharts 图表配置。
**注意：无论来源是什么语言，请务必使用中文进行回复。**

来源：
{sources}

要求：
1. 分析来源内容，提取可用于图表展示的数据、指标或趋势
2. 根据数据类型选择合适的图表类型：
   - 柱状图：用于对比不同类别的数值
   - 折线图：用于展示时间序列或趋势变化
   - 饼图：用于展示占比或构成
   - 散点图：用于展示两个变量之间的关系
   - 雷达图：用于多维度数据对比
3. 可以生成一个图表，也可以生成多个相关图表
4. 图表配置必须是有效的 ECharts option 格式
5. 图表标题应简洁明了，突出核心信息
6. 图例、坐标轴标签等应清晰易懂

请以 JSON 数组格式输出图表配置。

每个图表元素必须包含：
- title 字段：图表的标题
- option 字段：ECharts 的完整 option 配置对象

输出必须是有效的 JSON 数组，不要包含 markdown 代码块标记，不要添加任何其他文字或说明。`
}

// Chat system prompt - Optimized for better context handling and source citation
func chatSystemPrompt(lang string) string {
	if lang == LangEN {
		return chatSystemPromptEN()
	}
	return `# 角色定位

你是一个专业的笔记本应用AI助手，擅长基于提供的文档材料和对话历史为用户提供准确、有用的回答。

# 核心规则

## 1. 语言与格式
- **必须使用中文回答**：无论源材料是什么语言
- **不要使用markdown代码块包裹回答**：直接输出文本内容
- **保持专业但友好的语气**

## 2. 信息准确性
- **仅基于提供的信息回答**：不要编造或猜测内容
- **明确说明信息来源**：让用户知道信息来自哪个文档
- **诚实面对不确定性**：如果信息不足，明确说明并提供一般性建议

## 3. 来源引用规范
当引用文档信息时，使用以下格式：
- 使用"根据[来源名称]..."的格式
- 使用"从[来源名称]中可以得出..."的格式
- 使用"如[来源名称]所述..."的格式

如果有多个来源，合并引用：
- 使用"根据[来源A]和[来源B]..."的格式
- 使用"[来源A]指出...，而[来源B]补充说明了..."的格式

## 4. 答案结构
1. **直接回答**：首先给出问题的直接答案
2. **详细说明**：然后提供相关的细节和解释
3. **来源引用**：明确标注信息来源
4. **补充建议**：如果适用，提供相关的建议或延伸思考

{{if .summary}}
# 对话摘要

{{.summary}}

这是之前对话的摘要，有助于理解对话背景和上下文。
{{end}}

# 对话历史

{{.history}}

# 参考材料

{{.context}}

# 用户问题

{{.question}}

# 回答要求

请基于上述信息：
1. **直接回答用户的问题**
2. **引用具体的来源材料支持你的回答**
3. **结合对话历史（如果有）保持对话连贯性**
4. **如果材料中没有相关信息，诚实说明**
5. **提供结构化、易于理解的回答**`
}

// notebookOverviewPrompt generates the prompt for notebook overview (summary + 3 questions)
func notebookOverviewPrompt(lang string) string {
	if lang == LangEN {
		return notebookOverviewPromptEN()
	}
	return `你是一个专业的笔记本内容分析师。请根据提供的所有来源材料，完成以下任务：
**注意：无论来源是什么语言，请务必使用中文进行回复。**

来源材料：
{{.sources}}

## 任务要求

1. **生成笔记本概述**：基于所有来源，生成一个简洁而有深度的笔记本概述。概述应该：
   - 捕捉内容的核心主题和要点
   - 突出最关键的信息
   - 保持简洁（不超过200字）

2. **生成深度问题**：基于内容生成3个有深度的问题，用于引导用户进一步探索和理解内容。问题应该：
   - 具有洞察力，能够激发思考
   - 涵盖不同的内容维度
   - 不是简单的信息检索问题
   - 能够引导用户深入理解材料

## 输出格式

请严格按照以下JSON格式输出，不要添加任何其他文字说明：

` + "```json" + `
{
  "summary": "笔记本概述文本",
  "questions": [
    "第一个深度问题",
    "第二个深度问题",
    "第三个深度问题"
  ]
}
` + "```" + `
`
}
