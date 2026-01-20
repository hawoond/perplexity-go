package types

type SearchSource string

const (
	SearchSourceWeb        SearchSource = "web"
	SearchSourceAttachment SearchSource = "attachment"
)

type APIPublicSearchResult struct {
	Title       string        `json:"title"`
	URL         string        `json:"url"`
	Date        *string       `json:"date,omitempty"`
	LastUpdated *string       `json:"last_updated,omitempty"`
	Snippet     *string       `json:"snippet,omitempty"`
	Source      *SearchSource `json:"source,omitempty"`
}

type SearchMode string

const (
	SearchModeWeb      SearchMode = "web"
	SearchModeAcademic SearchMode = "academic"
	SearchModeSec      SearchMode = "sec"
)

type SearchRecencyFilter string

const (
	SearchRecencyFilterHour  SearchRecencyFilter = "hour"
	SearchRecencyFilterDay   SearchRecencyFilter = "day"
	SearchRecencyFilterWeek  SearchRecencyFilter = "week"
	SearchRecencyFilterMonth SearchRecencyFilter = "month"
	SearchRecencyFilterYear  SearchRecencyFilter = "year"
)

type SearchCreateParams struct {
	Query                   interface{}          `json:"query"`
	Country                 *string              `json:"country,omitempty"`
	DisplayServerTime       *bool                `json:"display_server_time,omitempty"`
	MaxResults              *int                 `json:"max_results,omitempty"`
	MaxTokens               *int                 `json:"max_tokens,omitempty"`
	MaxTokensPerPage        *int                 `json:"max_tokens_per_page,omitempty"`
	SearchAfterDateFilter   *string              `json:"search_after_date_filter,omitempty"`
	SearchBeforeDateFilter  *string              `json:"search_before_date_filter,omitempty"`
	SearchDomainFilter      []string             `json:"search_domain_filter,omitempty"`
	SearchLanguageFilter    []string             `json:"search_language_filter,omitempty"`
	SearchMode              *SearchMode          `json:"search_mode,omitempty"`
	SearchRecencyFilter     *SearchRecencyFilter `json:"search_recency_filter,omitempty"`
}

type SearchCreateResponse struct {
	Results []APIPublicSearchResult `json:"results"`
}
