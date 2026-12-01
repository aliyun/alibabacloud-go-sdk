// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSearchMediaByFaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCustomFilters(v string) *SearchMediaByFaceRequest
	GetCustomFilters() *string
	SetEntityId(v string) *SearchMediaByFaceRequest
	GetEntityId() *string
	SetFaceSearchToken(v string) *SearchMediaByFaceRequest
	GetFaceSearchToken() *string
	SetMediaType(v string) *SearchMediaByFaceRequest
	GetMediaType() *string
	SetNamespace(v string) *SearchMediaByFaceRequest
	GetNamespace() *string
	SetPageNo(v int32) *SearchMediaByFaceRequest
	GetPageNo() *int32
	SetPageSize(v int32) *SearchMediaByFaceRequest
	GetPageSize() *int32
	SetPersonImageUrl(v string) *SearchMediaByFaceRequest
	GetPersonImageUrl() *string
	SetSearchLibName(v string) *SearchMediaByFaceRequest
	GetSearchLibName() *string
	SetUtcCreate(v string) *SearchMediaByFaceRequest
	GetUtcCreate() *string
}

type SearchMediaByFaceRequest struct {
	// The custom filters. The value is a JSON string. Supported fields include the integer field intField1 and the string fields strField1 and strField2. You can select at most one match type for the same field. Filters for different fields are combined by using the AND operator.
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
	// The entity ID.
	//
	// example:
	//
	// 2d3bf1e35a1e42b5ab338d701efa****
	EntityId *string `json:"EntityId,omitempty" xml:"EntityId,omitempty"`
	// This parameter is used to determine whether the paginated results are returned under the same search conditions. It is used in conjunction with the FaceSearchToken parameter in the [exact search operation](https://help.aliyun.com/document_detail/612891.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// zxtest-huangxuan-2023-3-7-V1
	FaceSearchToken *string `json:"FaceSearchToken,omitempty" xml:"FaceSearchToken,omitempty"`
	// The media asset type. Valid values:
	//
	// - image: Image.
	//
	// - video: Video.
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
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries to return on each page. Default value: 10. Maximum value: 50.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The URL of the face image.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://****.oss-cn-shanghai.aliyuncs.com/input/huangxuan****.jpg
	PersonImageUrl *string `json:"PersonImageUrl,omitempty" xml:"PersonImageUrl,omitempty"`
	// The name of the search library.
	//
	// example:
	//
	// test1
	SearchLibName *string `json:"SearchLibName,omitempty" xml:"SearchLibName,omitempty"`
	// The creation time. The value is a timestamp in milliseconds. gte indicates greater than or equal to, and lte indicates less than or equal to.
	//
	// - Range match, such as {"gte":1761205662998,"lte":1771205662998}.
	//
	// example:
	//
	// {"gte":1761205662998,"lte":1771205662998}
	UtcCreate *string `json:"UtcCreate,omitempty" xml:"UtcCreate,omitempty"`
}

func (s SearchMediaByFaceRequest) String() string {
	return dara.Prettify(s)
}

func (s SearchMediaByFaceRequest) GoString() string {
	return s.String()
}

func (s *SearchMediaByFaceRequest) GetCustomFilters() *string {
	return s.CustomFilters
}

func (s *SearchMediaByFaceRequest) GetEntityId() *string {
	return s.EntityId
}

func (s *SearchMediaByFaceRequest) GetFaceSearchToken() *string {
	return s.FaceSearchToken
}

func (s *SearchMediaByFaceRequest) GetMediaType() *string {
	return s.MediaType
}

func (s *SearchMediaByFaceRequest) GetNamespace() *string {
	return s.Namespace
}

func (s *SearchMediaByFaceRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *SearchMediaByFaceRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SearchMediaByFaceRequest) GetPersonImageUrl() *string {
	return s.PersonImageUrl
}

func (s *SearchMediaByFaceRequest) GetSearchLibName() *string {
	return s.SearchLibName
}

func (s *SearchMediaByFaceRequest) GetUtcCreate() *string {
	return s.UtcCreate
}

func (s *SearchMediaByFaceRequest) SetCustomFilters(v string) *SearchMediaByFaceRequest {
	s.CustomFilters = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetEntityId(v string) *SearchMediaByFaceRequest {
	s.EntityId = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetFaceSearchToken(v string) *SearchMediaByFaceRequest {
	s.FaceSearchToken = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetMediaType(v string) *SearchMediaByFaceRequest {
	s.MediaType = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetNamespace(v string) *SearchMediaByFaceRequest {
	s.Namespace = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetPageNo(v int32) *SearchMediaByFaceRequest {
	s.PageNo = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetPageSize(v int32) *SearchMediaByFaceRequest {
	s.PageSize = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetPersonImageUrl(v string) *SearchMediaByFaceRequest {
	s.PersonImageUrl = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetSearchLibName(v string) *SearchMediaByFaceRequest {
	s.SearchLibName = &v
	return s
}

func (s *SearchMediaByFaceRequest) SetUtcCreate(v string) *SearchMediaByFaceRequest {
	s.UtcCreate = &v
	return s
}

func (s *SearchMediaByFaceRequest) Validate() error {
	return dara.Validate(s)
}
