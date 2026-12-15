// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWebSearchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentName(v string) *WebSearchRequest
	GetAgentName() *string
	SetIncludeOriginalUrl(v bool) *WebSearchRequest
	GetIncludeOriginalUrl() *bool
	SetIncludeScreenshot(v bool) *WebSearchRequest
	GetIncludeScreenshot() *bool
	SetMaxResults(v int32) *WebSearchRequest
	GetMaxResults() *int32
	SetQuery(v string) *WebSearchRequest
	GetQuery() *string
	SetRegionId(v string) *WebSearchRequest
	GetRegionId() *string
	SetReserved(v map[string]interface{}) *WebSearchRequest
	GetReserved() map[string]interface{}
	SetSearchEngine(v string) *WebSearchRequest
	GetSearchEngine() *string
	SetUrlScopeDomains(v string) *WebSearchRequest
	GetUrlScopeDomains() *string
	SetUrlScopeMode(v string) *WebSearchRequest
	GetUrlScopeMode() *string
}

type WebSearchRequest struct {
	// The name of the agent.
	//
	// example:
	//
	// codex
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
	// Specifies whether to return the original URLs of the search results on the search page. Default value: false. Currently, only Baidu search is supported. When set to true, the original URLs are returned in OriginalUrl if provided by the search engine.
	//
	// example:
	//
	// true
	IncludeOriginalUrl *bool `json:"IncludeOriginalUrl,omitempty" xml:"IncludeOriginalUrl,omitempty"`
	// Specifies whether to return screenshots of the search engine result pages. Default value: false. When set to true, you must use an engine that is available in the current region and supports screenshots. If the search is successful, the screenshots are returned in SearchPageScreenshots.
	//
	// example:
	//
	// true
	IncludeScreenshot *bool `json:"IncludeScreenshot,omitempty" xml:"IncludeScreenshot,omitempty"`
	// The maximum number of results to return. Default value: 10. Valid values: 1 to 50.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The search query statement.
	//
	// This parameter is required.
	//
	// example:
	//
	// Spring Boot
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The region ID. Supported regions include China North 2 (Beijing, `cn-beijing`) and Hong Kong (China) (`cn-hongkong`).
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// This parameter is reserved. You do not need to specify it.
	//
	// example:
	//
	// {}
	Reserved map[string]interface{} `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// Specifies the search engine. Valid values vary by region. If this parameter is omitted, the default search policy of the current region is used.
	//
	// example:
	//
	// baidu
	SearchEngine *string `json:"SearchEngine,omitempty" xml:"SearchEngine,omitempty"`
	// A comma-separated list of domain names. The list can contain up to 100 domain names and up to 20,480 characters in total. Subdomains are included by default.
	//
	// example:
	//
	// spring.io,docs.spring.io
	UrlScopeDomains *string `json:"UrlScopeDomains,omitempty" xml:"UrlScopeDomains,omitempty"`
	// The domain name scope mode. Valid values: allowOnly and deny. This parameter and UrlScopeDomains must be both omitted or both specified.
	//
	// example:
	//
	// allowOnly
	UrlScopeMode *string `json:"UrlScopeMode,omitempty" xml:"UrlScopeMode,omitempty"`
}

func (s WebSearchRequest) String() string {
	return dara.Prettify(s)
}

func (s WebSearchRequest) GoString() string {
	return s.String()
}

func (s *WebSearchRequest) GetAgentName() *string {
	return s.AgentName
}

func (s *WebSearchRequest) GetIncludeOriginalUrl() *bool {
	return s.IncludeOriginalUrl
}

func (s *WebSearchRequest) GetIncludeScreenshot() *bool {
	return s.IncludeScreenshot
}

func (s *WebSearchRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *WebSearchRequest) GetQuery() *string {
	return s.Query
}

func (s *WebSearchRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *WebSearchRequest) GetReserved() map[string]interface{} {
	return s.Reserved
}

func (s *WebSearchRequest) GetSearchEngine() *string {
	return s.SearchEngine
}

func (s *WebSearchRequest) GetUrlScopeDomains() *string {
	return s.UrlScopeDomains
}

func (s *WebSearchRequest) GetUrlScopeMode() *string {
	return s.UrlScopeMode
}

func (s *WebSearchRequest) SetAgentName(v string) *WebSearchRequest {
	s.AgentName = &v
	return s
}

func (s *WebSearchRequest) SetIncludeOriginalUrl(v bool) *WebSearchRequest {
	s.IncludeOriginalUrl = &v
	return s
}

func (s *WebSearchRequest) SetIncludeScreenshot(v bool) *WebSearchRequest {
	s.IncludeScreenshot = &v
	return s
}

func (s *WebSearchRequest) SetMaxResults(v int32) *WebSearchRequest {
	s.MaxResults = &v
	return s
}

func (s *WebSearchRequest) SetQuery(v string) *WebSearchRequest {
	s.Query = &v
	return s
}

func (s *WebSearchRequest) SetRegionId(v string) *WebSearchRequest {
	s.RegionId = &v
	return s
}

func (s *WebSearchRequest) SetReserved(v map[string]interface{}) *WebSearchRequest {
	s.Reserved = v
	return s
}

func (s *WebSearchRequest) SetSearchEngine(v string) *WebSearchRequest {
	s.SearchEngine = &v
	return s
}

func (s *WebSearchRequest) SetUrlScopeDomains(v string) *WebSearchRequest {
	s.UrlScopeDomains = &v
	return s
}

func (s *WebSearchRequest) SetUrlScopeMode(v string) *WebSearchRequest {
	s.UrlScopeMode = &v
	return s
}

func (s *WebSearchRequest) Validate() error {
	return dara.Validate(s)
}
