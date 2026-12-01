// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchMediaByAILabelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomFilters(v string) *SearchMediaByAILabelRequest
	GetCustomFilters() *string
	SetMatchingMode(v string) *SearchMediaByAILabelRequest
	GetMatchingMode() *string
	SetMediaId(v string) *SearchMediaByAILabelRequest
	GetMediaId() *string
	SetMediaType(v string) *SearchMediaByAILabelRequest
	GetMediaType() *string
	SetMultimodalSearchType(v string) *SearchMediaByAILabelRequest
	GetMultimodalSearchType() *string
	SetNamespace(v string) *SearchMediaByAILabelRequest
	GetNamespace() *string
	SetPageNo(v int32) *SearchMediaByAILabelRequest
	GetPageNo() *int32
	SetPageSize(v int32) *SearchMediaByAILabelRequest
	GetPageSize() *int32
	SetSearchLibName(v string) *SearchMediaByAILabelRequest
	GetSearchLibName() *string
	SetSortBy(v string) *SearchMediaByAILabelRequest
	GetSortBy() *string
	SetSpecificSearch(v bool) *SearchMediaByAILabelRequest
	GetSpecificSearch() *bool
	SetText(v string) *SearchMediaByAILabelRequest
	GetText() *string
	SetUtcCreate(v string) *SearchMediaByAILabelRequest
	GetUtcCreate() *string
}

type SearchMediaByAILabelRequest struct {
	// The custom filters. The value is a JSON string. Supported fields include the integer field intField1 and the string fields strField1 and strField2. You can select at most one matching method for the same field. Filters for different fields use the AND logical operator.
	//
	// - Exact match, such as {"intField1":12,"strField1":"abc"}.
	//
	// - Multi-value match, such as {"intField1":[12,13],"strField1":["abc","cd"]}.
	//
	// - Range match, such as {"intField1":{"gte":12,"lte":13}}.
	//
	// example:
	//
	// {"intField1":{"gte":12,"lte":13},"strField2":["cd","de"],"strField1":"abc"}
	CustomFilters *string `json:"CustomFilters,omitempty" xml:"CustomFilters,omitempty"`
	// The matching mode. Default value: fuzzy. Valid values:
	//
	// - fuzzy: Fuzzy match.
	//
	// - precise: Exact match. This mode takes effect only for newly added media assets.
	//
	// example:
	//
	// fuzzy
	MatchingMode *string `json:"MatchingMode,omitempty" xml:"MatchingMode,omitempty"`
	// The media asset ID. This parameter is required for fine search.
	//
	// example:
	//
	// ****c469e944b5a856828dc2****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media asset type. Valid values:
	//
	// - image: Image.
	//
	// - video: Video.
	//
	// - audio: Audio.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The multimodal search type. Default value: FullSearch. Valid values:
	//
	// - PersonName: Search by person name.
	//
	// - Ocr: Search by subtitle.
	//
	// - AiCategory: Search by AI categorization.
	//
	// - FullSearch: full text search.
	//
	// example:
	//
	// Ocr
	MultimodalSearchType *string `json:"MultimodalSearchType,omitempty" xml:"MultimodalSearchType,omitempty"`
	// The namespace.
	//
	// example:
	//
	// name-1
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries to return on each page. Default value: 10. Maximum value: 50.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The name of the search library.
	//
	// example:
	//
	// test-1
	SearchLibName *string `json:"SearchLibName,omitempty" xml:"SearchLibName,omitempty"`
	// The sorting method for query results. Valid values:
	//
	// - CreationTime:Desc: Sorts by creation time in descending order. This is the default value.
	//
	// - CreationTime:Asc: Sorts by creation time in ascending order.
	//
	// example:
	//
	// CreationTime:Desc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// Specifies whether to perform a fine search. Valid values:
	//
	// - true: Performs a fine search.
	//
	// - false: Performs a coarse search.
	//
	// example:
	//
	// true
	SpecificSearch *bool `json:"SpecificSearch,omitempty" xml:"SpecificSearch,omitempty"`
	// The search content.
	//
	// example:
	//
	// kite
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The creation time. The value is a timestamp in milliseconds. gte indicates greater than or equal to, and lte indicates less than or equal to.
	//
	// - Range match, such as {"gte":1761205662998,"lte":1771205662998}.
	//
	// example:
	//
	// {"gte":1761205662998,"lte":1771205662998}
	UtcCreate *string `json:"UtcCreate,omitempty" xml:"UtcCreate,omitempty"`
}

func (s SearchMediaByAILabelRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchMediaByAILabelRequest) GoString() string {
	return s.String()
}

func (s *SearchMediaByAILabelRequest) GetCustomFilters() *string {
	return s.CustomFilters
}

func (s *SearchMediaByAILabelRequest) GetMatchingMode() *string {
	return s.MatchingMode
}

func (s *SearchMediaByAILabelRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SearchMediaByAILabelRequest) GetMediaType() *string {
	return s.MediaType
}

func (s *SearchMediaByAILabelRequest) GetMultimodalSearchType() *string {
	return s.MultimodalSearchType
}

func (s *SearchMediaByAILabelRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *SearchMediaByAILabelRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *SearchMediaByAILabelRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SearchMediaByAILabelRequest) GetSearchLibName() *string {
	return s.SearchLibName
}

func (s *SearchMediaByAILabelRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *SearchMediaByAILabelRequest) GetSpecificSearch() *bool {
	return s.SpecificSearch
}

func (s *SearchMediaByAILabelRequest) GetText() *string {
	return s.Text
}

func (s *SearchMediaByAILabelRequest) GetUtcCreate() *string {
	return s.UtcCreate
}

func (s *SearchMediaByAILabelRequest) SetCustomFilters(v string) *SearchMediaByAILabelRequest {
	s.CustomFilters = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetMatchingMode(v string) *SearchMediaByAILabelRequest {
	s.MatchingMode = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetMediaId(v string) *SearchMediaByAILabelRequest {
	s.MediaId = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetMediaType(v string) *SearchMediaByAILabelRequest {
	s.MediaType = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetMultimodalSearchType(v string) *SearchMediaByAILabelRequest {
	s.MultimodalSearchType = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetNamespace(v string) *SearchMediaByAILabelRequest {
	s.Namespace = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetPageNo(v int32) *SearchMediaByAILabelRequest {
	s.PageNo = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetPageSize(v int32) *SearchMediaByAILabelRequest {
	s.PageSize = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetSearchLibName(v string) *SearchMediaByAILabelRequest {
	s.SearchLibName = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetSortBy(v string) *SearchMediaByAILabelRequest {
	s.SortBy = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetSpecificSearch(v bool) *SearchMediaByAILabelRequest {
	s.SpecificSearch = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetText(v string) *SearchMediaByAILabelRequest {
	s.Text = &v
	return s
}

func (s *SearchMediaByAILabelRequest) SetUtcCreate(v string) *SearchMediaByAILabelRequest {
	s.UtcCreate = &v
	return s
}

func (s *SearchMediaByAILabelRequest) Validate() error {
	return dara.Validate(s)
}
