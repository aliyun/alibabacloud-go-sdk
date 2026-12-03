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
	Reserved map[string]interface{} `json:"Reserved,omitempty" xml:"Reserved,omitempty"`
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

func (s WebSearchRequest) String() string {
	return dara.Prettify(s)
}

func (s WebSearchRequest) GoString() string {
	return s.String()
}

func (s *WebSearchRequest) GetAgentName() *string {
	return s.AgentName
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
