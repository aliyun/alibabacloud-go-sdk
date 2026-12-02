// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iWebSearchResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *WebSearchResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *WebSearchResponseBody
	GetErrorMessage() *string
	SetHttpStatusCode(v int32) *WebSearchResponseBody
	GetHttpStatusCode() *int32
	SetQuery(v string) *WebSearchResponseBody
	GetQuery() *string
	SetRequestId(v string) *WebSearchResponseBody
	GetRequestId() *string
	SetSearchResult(v []*WebSearchResponseBodySearchResult) *WebSearchResponseBody
	GetSearchResult() []*WebSearchResponseBodySearchResult
	SetSuccess(v bool) *WebSearchResponseBody
	GetSuccess() *bool
	SetTotalResults(v int32) *WebSearchResponseBody
	GetTotalResults() *int32
}

type WebSearchResponseBody struct {
	// The error code.
	//
	// example:
	//
	// ErrorMessage Code
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// ErrorMessage Example
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The search query statement.
	//
	// example:
	//
	// Spring Boot
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A30D0930-xxxx-xxxx-xxxx-C2C661CC8B58
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of search results.
	SearchResult []*WebSearchResponseBodySearchResult `json:"SearchResult,omitempty" xml:"SearchResult,omitempty" type:"Repeated"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The actual total number of returned results.
	//
	// example:
	//
	// 10
	TotalResults *int32 `json:"TotalResults,omitempty" xml:"TotalResults,omitempty"`
}

func (s WebSearchResponseBody) String() string {
	return dara.Prettify(s)
}

func (s WebSearchResponseBody) GoString() string {
	return s.String()
}

func (s *WebSearchResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *WebSearchResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *WebSearchResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *WebSearchResponseBody) GetQuery() *string {
	return s.Query
}

func (s *WebSearchResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *WebSearchResponseBody) GetSearchResult() []*WebSearchResponseBodySearchResult {
	return s.SearchResult
}

func (s *WebSearchResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *WebSearchResponseBody) GetTotalResults() *int32 {
	return s.TotalResults
}

func (s *WebSearchResponseBody) SetErrorCode(v string) *WebSearchResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *WebSearchResponseBody) SetErrorMessage(v string) *WebSearchResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *WebSearchResponseBody) SetHttpStatusCode(v int32) *WebSearchResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *WebSearchResponseBody) SetQuery(v string) *WebSearchResponseBody {
	s.Query = &v
	return s
}

func (s *WebSearchResponseBody) SetRequestId(v string) *WebSearchResponseBody {
	s.RequestId = &v
	return s
}

func (s *WebSearchResponseBody) SetSearchResult(v []*WebSearchResponseBodySearchResult) *WebSearchResponseBody {
	s.SearchResult = v
	return s
}

func (s *WebSearchResponseBody) SetSuccess(v bool) *WebSearchResponseBody {
	s.Success = &v
	return s
}

func (s *WebSearchResponseBody) SetTotalResults(v int32) *WebSearchResponseBody {
	s.TotalResults = &v
	return s
}

func (s *WebSearchResponseBody) Validate() error {
	if s.SearchResult != nil {
		for _, item := range s.SearchResult {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type WebSearchResponseBodySearchResult struct {
	// The summary of the web page content.
	//
	// example:
	//
	// Spring Boot makes it easy to create stand-alone, production-grade Spring based Applications.
	Snippet *string `json:"Snippet,omitempty" xml:"Snippet,omitempty"`
	// The title of the web page.
	//
	// example:
	//
	// Spring Boot
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The URL of the web page.
	//
	// example:
	//
	// https://xxx/projects/spring-boot
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s WebSearchResponseBodySearchResult) String() string {
	return dara.Prettify(s)
}

func (s WebSearchResponseBodySearchResult) GoString() string {
	return s.String()
}

func (s *WebSearchResponseBodySearchResult) GetSnippet() *string {
	return s.Snippet
}

func (s *WebSearchResponseBodySearchResult) GetTitle() *string {
	return s.Title
}

func (s *WebSearchResponseBodySearchResult) GetUrl() *string {
	return s.Url
}

func (s *WebSearchResponseBodySearchResult) SetSnippet(v string) *WebSearchResponseBodySearchResult {
	s.Snippet = &v
	return s
}

func (s *WebSearchResponseBodySearchResult) SetTitle(v string) *WebSearchResponseBodySearchResult {
	s.Title = &v
	return s
}

func (s *WebSearchResponseBodySearchResult) SetUrl(v string) *WebSearchResponseBodySearchResult {
	s.Url = &v
	return s
}

func (s *WebSearchResponseBodySearchResult) Validate() error {
	return dara.Validate(s)
}
