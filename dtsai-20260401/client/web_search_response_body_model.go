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
	SetSearchPageScreenshots(v []*WebSearchResponseBodySearchPageScreenshots) *WebSearchResponseBody
	GetSearchPageScreenshots() []*WebSearchResponseBodySearchPageScreenshots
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
	// The search query statement returned when the synchronous search is successful.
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
	// The list of screenshots of the search engine result pages returned when the synchronous search is successful and IncludeScreenshot is set to true. An empty array is returned if no screenshots are available.
	SearchPageScreenshots []*WebSearchResponseBodySearchPageScreenshots `json:"SearchPageScreenshots,omitempty" xml:"SearchPageScreenshots,omitempty" type:"Repeated"`
	// The list of results returned when the synchronous search is successful.
	SearchResult []*WebSearchResponseBodySearchResult `json:"SearchResult,omitempty" xml:"SearchResult,omitempty" type:"Repeated"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of actual results returned when the synchronous search is successful.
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

func (s *WebSearchResponseBody) GetSearchPageScreenshots() []*WebSearchResponseBodySearchPageScreenshots {
	return s.SearchPageScreenshots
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

func (s *WebSearchResponseBody) SetSearchPageScreenshots(v []*WebSearchResponseBodySearchPageScreenshots) *WebSearchResponseBody {
	s.SearchPageScreenshots = v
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
	if s.SearchPageScreenshots != nil {
		for _, item := range s.SearchPageScreenshots {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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

type WebSearchResponseBodySearchPageScreenshots struct {
	// The Base64 encoding of the original screenshot bytes.
	//
	// example:
	//
	// iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jZ1sAAAAASUVORK5CYII=
	DataBase64 *string `json:"DataBase64,omitempty" xml:"DataBase64,omitempty"`
	// The error message returned when the screenshot generation for the page fails.
	//
	// example:
	//
	// TargetClosedError
	Error *string `json:"Error,omitempty" xml:"Error,omitempty"`
	// The media type of the screenshot data, such as image/jpeg.
	//
	// example:
	//
	// image/png
	MimeType *string `json:"MimeType,omitempty" xml:"MimeType,omitempty"`
	// The starting offset of the search engine result page, starting from 0.
	//
	// example:
	//
	// 0
	PageOffset *int32 `json:"PageOffset,omitempty" xml:"PageOffset,omitempty"`
	// The URL of the search engine result page for which the screenshot is generated.
	//
	// example:
	//
	// https://www.baidu.com/s?wd=DTS
	PageUrl *string `json:"PageUrl,omitempty" xml:"PageUrl,omitempty"`
	// The list of result URLs on the search result page.
	ResultUrls []*string `json:"ResultUrls,omitempty" xml:"ResultUrls,omitempty" type:"Repeated"`
	// The search engine that generated the result page screenshot.
	//
	// example:
	//
	// baidu
	SearchEngine *string `json:"SearchEngine,omitempty" xml:"SearchEngine,omitempty"`
}

func (s WebSearchResponseBodySearchPageScreenshots) String() string {
	return dara.Prettify(s)
}

func (s WebSearchResponseBodySearchPageScreenshots) GoString() string {
	return s.String()
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetDataBase64() *string {
	return s.DataBase64
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetError() *string {
	return s.Error
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetMimeType() *string {
	return s.MimeType
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetPageOffset() *int32 {
	return s.PageOffset
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetPageUrl() *string {
	return s.PageUrl
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetResultUrls() []*string {
	return s.ResultUrls
}

func (s *WebSearchResponseBodySearchPageScreenshots) GetSearchEngine() *string {
	return s.SearchEngine
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetDataBase64(v string) *WebSearchResponseBodySearchPageScreenshots {
	s.DataBase64 = &v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetError(v string) *WebSearchResponseBodySearchPageScreenshots {
	s.Error = &v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetMimeType(v string) *WebSearchResponseBodySearchPageScreenshots {
	s.MimeType = &v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetPageOffset(v int32) *WebSearchResponseBodySearchPageScreenshots {
	s.PageOffset = &v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetPageUrl(v string) *WebSearchResponseBodySearchPageScreenshots {
	s.PageUrl = &v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetResultUrls(v []*string) *WebSearchResponseBodySearchPageScreenshots {
	s.ResultUrls = v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) SetSearchEngine(v string) *WebSearchResponseBodySearchPageScreenshots {
	s.SearchEngine = &v
	return s
}

func (s *WebSearchResponseBodySearchPageScreenshots) Validate() error {
	return dara.Validate(s)
}

type WebSearchResponseBodySearchResult struct {
	// The original URL of the result on the search engine result page, which retains the address before redirection. This parameter is returned when IncludeOriginalUrl is set to true and the search engine provides the URL.
	//
	// example:
	//
	// https://www.baidu.com/link?url=example
	OriginalUrl *string `json:"OriginalUrl,omitempty" xml:"OriginalUrl,omitempty"`
	// The search engine from which the result is retrieved.
	//
	// example:
	//
	// baidu
	SearchEngine *string `json:"SearchEngine,omitempty" xml:"SearchEngine,omitempty"`
	// The URL of the search engine result page that contains the result.
	//
	// example:
	//
	// https://www.baidu.com/s?wd=DTS
	SearchEngineUrl *string `json:"SearchEngineUrl,omitempty" xml:"SearchEngineUrl,omitempty"`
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

func (s *WebSearchResponseBodySearchResult) GetOriginalUrl() *string {
	return s.OriginalUrl
}

func (s *WebSearchResponseBodySearchResult) GetSearchEngine() *string {
	return s.SearchEngine
}

func (s *WebSearchResponseBodySearchResult) GetSearchEngineUrl() *string {
	return s.SearchEngineUrl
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

func (s *WebSearchResponseBodySearchResult) SetOriginalUrl(v string) *WebSearchResponseBodySearchResult {
	s.OriginalUrl = &v
	return s
}

func (s *WebSearchResponseBodySearchResult) SetSearchEngine(v string) *WebSearchResponseBodySearchResult {
	s.SearchEngine = &v
	return s
}

func (s *WebSearchResponseBodySearchResult) SetSearchEngineUrl(v string) *WebSearchResponseBodySearchResult {
	s.SearchEngineUrl = &v
	return s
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
