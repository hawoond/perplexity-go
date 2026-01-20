package types

type ChatRole string

const (
	ChatRoleSystem    ChatRole = "system"
	ChatRoleUser      ChatRole = "user"
	ChatRoleAssistant ChatRole = "assistant"
	ChatRoleTool      ChatRole = "tool"
)

type ContentType string

const (
	ContentTypeText     ContentType = "text"
	ContentTypeImageURL ContentType = "image_url"
	ContentTypeFileURL  ContentType = "file_url"
	ContentTypePdfURL   ContentType = "pdf_url"
	ContentTypeVideoURL ContentType = "video_url"
)

type TextContent struct {
	Type ContentType `json:"type"`
	Text string      `json:"text"`
}

type ImageURLContent struct {
	Type     ContentType `json:"type"`
	ImageURL interface{} `json:"image_url"`
}

type FileURLContent struct {
	Type     ContentType `json:"type"`
	FileURL  interface{} `json:"file_url"`
	FileName *string     `json:"file_name,omitempty"`
}

type PdfURLContent struct {
	Type   ContentType `json:"type"`
	PdfURL interface{} `json:"pdf_url"`
}

type VideoURLContent struct {
	Type     ContentType `json:"type"`
	VideoURL interface{} `json:"video_url"`
}

type URLObject struct {
	URL string `json:"url"`
}

type VideoURLObject struct {
	URL           string      `json:"url"`
	FrameInterval interface{} `json:"frame_interval,omitempty"`
}

type ContentPart interface{}

type ReasoningStepAgentProgress struct {
	Action     *string `json:"action,omitempty"`
	Screenshot *string `json:"screenshot,omitempty"`
	URL        *string `json:"url,omitempty"`
}

type ReasoningStepBrowserAgent struct {
	Result string `json:"result"`
	URL    string `json:"url"`
}

type ReasoningStepBrowserToolExecution struct {
	Tool map[string]interface{} `json:"tool"`
}

type ReasoningStepExecutePython struct {
	Code   string `json:"code"`
	Result string `json:"result"`
}

type ReasoningStepFetchURLContent struct {
	Contents []APIPublicSearchResult `json:"contents"`
}

type ReasoningStepFileAttachmentSearch struct {
	AttachmentURLs []string `json:"attachment_urls"`
}

type ReasoningStepWebSearch struct {
	SearchKeywords []string                `json:"search_keywords"`
	SearchResults  []APIPublicSearchResult `json:"search_results"`
}

type ReasoningStep struct {
	Thought                string                                 `json:"thought"`
	AgentProgress          *ReasoningStepAgentProgress            `json:"agent_progress,omitempty"`
	BrowserAgent           *ReasoningStepBrowserAgent             `json:"browser_agent,omitempty"`
	BrowserToolExecution   *ReasoningStepBrowserToolExecution     `json:"browser_tool_execution,omitempty"`
	ExecutePython          *ReasoningStepExecutePython            `json:"execute_python,omitempty"`
	FetchURLContent        *ReasoningStepFetchURLContent          `json:"fetch_url_content,omitempty"`
	FileAttachmentSearch   *ReasoningStepFileAttachmentSearch     `json:"file_attachment_search,omitempty"`
	Type                   *string                                `json:"type,omitempty"`
	WebSearch              *ReasoningStepWebSearch                `json:"web_search,omitempty"`
}

type ToolCallFunction struct {
	Arguments *string `json:"arguments,omitempty"`
	Name      *string `json:"name,omitempty"`
}

type ToolCall struct {
	ID       *string           `json:"id,omitempty"`
	Function *ToolCallFunction `json:"function,omitempty"`
	Type     *string           `json:"type,omitempty"`
}

type ChatMessageInput struct {
	Content        interface{}      `json:"content"`
	Role           ChatRole         `json:"role"`
	ReasoningSteps []ReasoningStep  `json:"reasoning_steps,omitempty"`
	ToolCalls      []ToolCall       `json:"tool_calls,omitempty"`
}
