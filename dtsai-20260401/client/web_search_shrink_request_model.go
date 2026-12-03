// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWebSearchShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentName(v string) *WebSearchShrinkRequest
	GetAgentName() *string
	SetMaxResults(v int32) *WebSearchShrinkRequest
	GetMaxResults() *int32
	SetQuery(v string) *WebSearchShrinkRequest
	GetQuery() *string
	SetRegionId(v string) *WebSearchShrinkRequest
	GetRegionId() *string
	SetReservedShrink(v string) *WebSearchShrinkRequest
	GetReservedShrink() *string
	SetSearchEngine(v string) *WebSearchShrinkRequest
	GetSearchEngine() *string
	SetUrlScopeDomains(v string) *WebSearchShrinkRequest
	GetUrlScopeDomains() *string
	SetUrlScopeMode(v string) *WebSearchShrinkRequest
	GetUrlScopeMode() *string
}

type WebSearchShrinkRequest struct {
	// The name of the agent.
	//
	// example:
	//
	// codex
	AgentName *string `json:"AgentName,omitempty" xml:"AgentName,omitempty"`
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
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// Reserved for the system. You do not need to specify this parameter.
	//
	// example:
	//
	// {}
	ReservedShrink *string `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
	// The search engine to use. A value of baidu specifies Baidu Search. If this parameter is omitted, the current default search policy of the service is used.
	//
	// example:
	//
	// baidu
	SearchEngine *string `json:"SearchEngine,omitempty" xml:"SearchEngine,omitempty"`
	// A comma-separated list of domain names. The list can contain up to 100 domain names and be up to 20,480 characters in length. Subdomains are included by default.
	//
	// example:
	//
	// spring.io,docs.spring.io
	UrlScopeDomains *string `json:"UrlScopeDomains,omitempty" xml:"UrlScopeDomains,omitempty"`
	// The domain name scope mode. Valid values: allowOnly and deny. This parameter must be specified or omitted together with UrlScopeDomains.
	//
	// example:
	//
	// allowOnly
	UrlScopeMode *string `json:"UrlScopeMode,omitempty" xml:"UrlScopeMode,omitempty"`
}

func (s WebSearchShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s WebSearchShrinkRequest) GoString() string {
	return s.String()
}

func (s *WebSearchShrinkRequest) GetAgentName() *string {
	return s.AgentName
}

func (s *WebSearchShrinkRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *WebSearchShrinkRequest) GetQuery() *string {
	return s.Query
}

func (s *WebSearchShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *WebSearchShrinkRequest) GetReservedShrink() *string {
	return s.ReservedShrink
}

func (s *WebSearchShrinkRequest) GetSearchEngine() *string {
	return s.SearchEngine
}

func (s *WebSearchShrinkRequest) GetUrlScopeDomains() *string {
	return s.UrlScopeDomains
}

func (s *WebSearchShrinkRequest) GetUrlScopeMode() *string {
	return s.UrlScopeMode
}

func (s *WebSearchShrinkRequest) SetAgentName(v string) *WebSearchShrinkRequest {
	s.AgentName = &v
	return s
}

func (s *WebSearchShrinkRequest) SetMaxResults(v int32) *WebSearchShrinkRequest {
	s.MaxResults = &v
	return s
}

func (s *WebSearchShrinkRequest) SetQuery(v string) *WebSearchShrinkRequest {
	s.Query = &v
	return s
}

func (s *WebSearchShrinkRequest) SetRegionId(v string) *WebSearchShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *WebSearchShrinkRequest) SetReservedShrink(v string) *WebSearchShrinkRequest {
	s.ReservedShrink = &v
	return s
}

func (s *WebSearchShrinkRequest) SetSearchEngine(v string) *WebSearchShrinkRequest {
	s.SearchEngine = &v
	return s
}

func (s *WebSearchShrinkRequest) SetUrlScopeDomains(v string) *WebSearchShrinkRequest {
	s.UrlScopeDomains = &v
	return s
}

func (s *WebSearchShrinkRequest) SetUrlScopeMode(v string) *WebSearchShrinkRequest {
	s.UrlScopeMode = &v
	return s
}

func (s *WebSearchShrinkRequest) Validate() error {
	return dara.Validate(s)
}
