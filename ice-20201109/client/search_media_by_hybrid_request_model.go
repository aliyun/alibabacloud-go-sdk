// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchMediaByHybridRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomFilters(v string) *SearchMediaByHybridRequest
	GetCustomFilters() *string
	SetMediaId(v string) *SearchMediaByHybridRequest
	GetMediaId() *string
	SetMediaType(v string) *SearchMediaByHybridRequest
	GetMediaType() *string
	SetNamespace(v string) *SearchMediaByHybridRequest
	GetNamespace() *string
	SetPageNo(v int32) *SearchMediaByHybridRequest
	GetPageNo() *int32
	SetPageSize(v int32) *SearchMediaByHybridRequest
	GetPageSize() *int32
	SetSearchLibName(v string) *SearchMediaByHybridRequest
	GetSearchLibName() *string
	SetText(v string) *SearchMediaByHybridRequest
	GetText() *string
	SetUtcCreate(v string) *SearchMediaByHybridRequest
	GetUtcCreate() *string
}

type SearchMediaByHybridRequest struct {
	// The custom filter. The value is a JSON string. The supported fields include the integer field intField1 and the string fields strField1 and strField2. You can specify at most one match type for a single field. Filters for different fields are combined by using the AND logical operator.
	//
	// - Exact match. Example: {"intField1":12,"strField1":"abc"}.
	//
	// - Multi-value match. Example: {"intField1":[12,13],"strField1":["abc","cd"]}.
	//
	// - Range match. Example: {"intField1":{"gte":12,"lte":13}}.
	//
	// example:
	//
	// {"intField1":{"gte":12,"lte":13},"strField2":["cd","de"],"strField1":"abc"}
	CustomFilters *string `json:"CustomFilters,omitempty" xml:"CustomFilters,omitempty"`
	// The media asset ID. If specified, the detailed hit information of the media asset is returned.
	//
	// example:
	//
	// ****c469e944b5a856828dc2****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The media asset type.
	//
	// example:
	//
	// video
	MediaType *string `json:"MediaType,omitempty" xml:"MediaType,omitempty"`
	// The namespace.
	//
	// example:
	//
	// name-1
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The current page number. Default value: 1.
	//
	// Valid values:
	//
	// - image: Images.
	//
	// - video: Videos.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries returned per page. Default value: 10. Maximum value: 50.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search library.
	//
	// example:
	//
	// test-1
	SearchLibName *string `json:"SearchLibName,omitempty" xml:"SearchLibName,omitempty"`
	// The search content.
	//
	// example:
	//
	// Two pandas are fighting
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The creation time. The value is a millisecond timestamp. gte indicates greater than or equal to, and lte indicates less than or equal to.
	//
	// - Range match. Example: {"gte":1761205662998,"lte":1771205662998}.
	//
	// example:
	//
	// {"gte":1761205662998,"lte":1771205662998}
	UtcCreate *string `json:"UtcCreate,omitempty" xml:"UtcCreate,omitempty"`
}

func (s SearchMediaByHybridRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchMediaByHybridRequest) GoString() string {
	return s.String()
}

func (s *SearchMediaByHybridRequest) GetCustomFilters() *string {
	return s.CustomFilters
}

func (s *SearchMediaByHybridRequest) GetMediaId() *string {
	return s.MediaId
}

func (s *SearchMediaByHybridRequest) GetMediaType() *string {
	return s.MediaType
}

func (s *SearchMediaByHybridRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *SearchMediaByHybridRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *SearchMediaByHybridRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SearchMediaByHybridRequest) GetSearchLibName() *string {
	return s.SearchLibName
}

func (s *SearchMediaByHybridRequest) GetText() *string {
	return s.Text
}

func (s *SearchMediaByHybridRequest) GetUtcCreate() *string {
	return s.UtcCreate
}

func (s *SearchMediaByHybridRequest) SetCustomFilters(v string) *SearchMediaByHybridRequest {
	s.CustomFilters = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetMediaId(v string) *SearchMediaByHybridRequest {
	s.MediaId = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetMediaType(v string) *SearchMediaByHybridRequest {
	s.MediaType = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetNamespace(v string) *SearchMediaByHybridRequest {
	s.Namespace = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetPageNo(v int32) *SearchMediaByHybridRequest {
	s.PageNo = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetPageSize(v int32) *SearchMediaByHybridRequest {
	s.PageSize = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetSearchLibName(v string) *SearchMediaByHybridRequest {
	s.SearchLibName = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetText(v string) *SearchMediaByHybridRequest {
	s.Text = &v
	return s
}

func (s *SearchMediaByHybridRequest) SetUtcCreate(v string) *SearchMediaByHybridRequest {
	s.UtcCreate = &v
	return s
}

func (s *SearchMediaByHybridRequest) Validate() error {
	return dara.Validate(s)
}
