package types

type FinishReason string

const (
	FinishReasonStop   FinishReason = "stop"
	FinishReasonLength FinishReason = "length"
)

type StreamChunkStatus string

const (
	StreamChunkStatusPending   StreamChunkStatus = "PENDING"
	StreamChunkStatusCompleted StreamChunkStatus = "COMPLETED"
)

type StreamChunkType string

const (
	StreamChunkTypeMessage      StreamChunkType = "message"
	StreamChunkTypeInfo         StreamChunkType = "info"
	StreamChunkTypeEndOfStream  StreamChunkType = "end_of_stream"
)

type ChatMessageOutput struct {
	Content        interface{}     `json:"content"`
	Role           ChatRole        `json:"role"`
	ReasoningSteps []ReasoningStep `json:"reasoning_steps,omitempty"`
	ToolCalls      []ToolCall      `json:"tool_calls,omitempty"`
}

type Choice struct {
	Delta        ChatMessageOutput `json:"delta"`
	Index        int               `json:"index"`
	Message      ChatMessageOutput `json:"message"`
	FinishReason *FinishReason     `json:"finish_reason,omitempty"`
}

type Cost struct {
	InputTokensCost     float64  `json:"input_tokens_cost"`
	OutputTokensCost    float64  `json:"output_tokens_cost"`
	TotalCost           float64  `json:"total_cost"`
	CitationTokensCost  *float64 `json:"citation_tokens_cost,omitempty"`
	ReasoningTokensCost *float64 `json:"reasoning_tokens_cost,omitempty"`
	RequestCost         *float64 `json:"request_cost,omitempty"`
	SearchQueriesCost   *float64 `json:"search_queries_cost,omitempty"`
}

type UsageInfo struct {
	CompletionTokens  int     `json:"completion_tokens"`
	Cost              Cost    `json:"cost"`
	PromptTokens      int     `json:"prompt_tokens"`
	TotalTokens       int     `json:"total_tokens"`
	CitationTokens    *int    `json:"citation_tokens,omitempty"`
	NumSearchQueries  *int    `json:"num_search_queries,omitempty"`
	ReasoningTokens   *int    `json:"reasoning_tokens,omitempty"`
	SearchContextSize *string `json:"search_context_size,omitempty"`
}

type StreamChunk struct {
	ID            string                  `json:"id"`
	Choices       []Choice                `json:"choices"`
	Created       int64                   `json:"created"`
	Model         string                  `json:"model"`
	Citations     []string                `json:"citations,omitempty"`
	Object        *string                 `json:"object,omitempty"`
	SearchResults []APIPublicSearchResult `json:"search_results,omitempty"`
	Status        *StreamChunkStatus      `json:"status,omitempty"`
	Type          *StreamChunkType        `json:"type,omitempty"`
	Usage         *UsageInfo              `json:"usage,omitempty"`
}

type ReasoningEffort string

const (
	ReasoningEffortMinimal ReasoningEffort = "minimal"
	ReasoningEffortLow     ReasoningEffort = "low"
	ReasoningEffortMedium  ReasoningEffort = "medium"
	ReasoningEffortHigh    ReasoningEffort = "high"
)

type ToolChoice string

const (
	ToolChoiceNone     ToolChoice = "none"
	ToolChoiceAuto     ToolChoice = "auto"
	ToolChoiceRequired ToolChoice = "required"
)

type StreamMode string

const (
	StreamModeFull    StreamMode = "full"
	StreamModeConcise StreamMode = "concise"
)

type ResponseFormat struct {
	Type       string                 `json:"type,omitempty"`
	JSONSchema map[string]interface{} `json:"json_schema,omitempty"`
}

type Tool struct {
	Type     string                 `json:"type"`
	Function map[string]interface{} `json:"function"`
}

type WebSearchOptions struct{}

type CompletionCreateParams struct {
	Messages                   []ChatMessageInput    `json:"messages"`
	Model                      string                `json:"model"`
	Stream                     *bool                 `json:"stream,omitempty"`
	DebugProSearch             *bool                 `json:"_debug_pro_search,omitempty"`
	Inputs                     []int                 `json:"_inputs,omitempty"`
	IsBrowserAgent             *bool                 `json:"_is_browser_agent,omitempty"`
	PromptTokenLength          *int                  `json:"_prompt_token_length,omitempty"`
	BestOf                     *int                  `json:"best_of,omitempty"`
	Country                    *string               `json:"country,omitempty"`
	CumLogprobs                *bool                 `json:"cum_logprobs,omitempty"`
	DisableSearch              *bool                 `json:"disable_search,omitempty"`
	DiverseFirstToken          *bool                 `json:"diverse_first_token,omitempty"`
	EnableSearchClassifier     *bool                 `json:"enable_search_classifier,omitempty"`
	FileWorkspaceID            *string               `json:"file_workspace_id,omitempty"`
	FrequencyPenalty           *float64              `json:"frequency_penalty,omitempty"`
	HasImageURL                *bool                 `json:"has_image_url,omitempty"`
	ImageDomainFilter          []string              `json:"image_domain_filter,omitempty"`
	ImageFormatFilter          []string              `json:"image_format_filter,omitempty"`
	LanguagePreference         *string               `json:"language_preference,omitempty"`
	LastUpdatedAfterFilter     *string               `json:"last_updated_after_filter,omitempty"`
	LastUpdatedBeforeFilter    *string               `json:"last_updated_before_filter,omitempty"`
	Latitude                   *float64              `json:"latitude,omitempty"`
	Logprobs                   *bool                 `json:"logprobs,omitempty"`
	Longitude                  *float64              `json:"longitude,omitempty"`
	MaxTokens                  *int                  `json:"max_tokens,omitempty"`
	N                          *int                  `json:"n,omitempty"`
	NumImages                  *int                  `json:"num_images,omitempty"`
	NumSearchResults           *int                  `json:"num_search_results,omitempty"`
	ParallelToolCalls          *bool                 `json:"parallel_tool_calls,omitempty"`
	PresencePenalty            *float64              `json:"presence_penalty,omitempty"`
	RankingModel               *string               `json:"ranking_model,omitempty"`
	ReasoningEffort            *ReasoningEffort      `json:"reasoning_effort,omitempty"`
	ResponseFormat             *ResponseFormat       `json:"response_format,omitempty"`
	ResponseMetadata           map[string]interface{} `json:"response_metadata,omitempty"`
	ReturnImages               *bool                 `json:"return_images,omitempty"`
	ReturnRelatedQuestions     *bool                 `json:"return_related_questions,omitempty"`
	SafeSearch                 *bool                 `json:"safe_search,omitempty"`
	SearchAfterDateFilter      *string               `json:"search_after_date_filter,omitempty"`
	SearchBeforeDateFilter     *string               `json:"search_before_date_filter,omitempty"`
	SearchDomainFilter         []string              `json:"search_domain_filter,omitempty"`
	SearchInternalProperties   map[string]interface{} `json:"search_internal_properties,omitempty"`
	SearchLanguageFilter       []string              `json:"search_language_filter,omitempty"`
	SearchMode                 *SearchMode           `json:"search_mode,omitempty"`
	SearchRecencyFilter        *SearchRecencyFilter  `json:"search_recency_filter,omitempty"`
	SearchTenant               *string               `json:"search_tenant,omitempty"`
	Stop                       interface{}           `json:"stop,omitempty"`
	StreamMode                 *StreamMode           `json:"stream_mode,omitempty"`
	Temperature                *float64              `json:"temperature,omitempty"`
	ThreadID                   *string               `json:"thread_id,omitempty"`
	ToolChoice                 *ToolChoice           `json:"tool_choice,omitempty"`
	Tools                      []Tool                `json:"tools,omitempty"`
	TopK                       *int                  `json:"top_k,omitempty"`
	TopLogprobs                *int                  `json:"top_logprobs,omitempty"`
	TopP                       *float64              `json:"top_p,omitempty"`
	UpdatedAfterTimestamp      *int64                `json:"updated_after_timestamp,omitempty"`
	UpdatedBeforeTimestamp     *int64                `json:"updated_before_timestamp,omitempty"`
	UseThreads                 *bool                 `json:"use_threads,omitempty"`
	WebSearchOptions           *WebSearchOptions     `json:"web_search_options,omitempty"`
}
