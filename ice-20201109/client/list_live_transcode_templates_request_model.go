// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListLiveTranscodeTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCategory(v string) *ListLiveTranscodeTemplatesRequest
	GetCategory() *string
	SetKeyWord(v string) *ListLiveTranscodeTemplatesRequest
	GetKeyWord() *string
	SetPageNo(v int32) *ListLiveTranscodeTemplatesRequest
	GetPageNo() *int32
	SetPageSize(v int32) *ListLiveTranscodeTemplatesRequest
	GetPageSize() *int32
	SetSortBy(v string) *ListLiveTranscodeTemplatesRequest
	GetSortBy() *string
	SetType(v string) *ListLiveTranscodeTemplatesRequest
	GetType() *string
	SetVideoCodec(v string) *ListLiveTranscodeTemplatesRequest
	GetVideoCodec() *string
}

type ListLiveTranscodeTemplatesRequest struct {
	// The template category. Valid values:
	//
	// - system: System.
	//
	// - customized: Custom.
	//
	// example:
	//
	// customized
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The search keyword. You can search by template ID or name. Fuzzy match is supported for template names.
	//
	// example:
	//
	// my_template
	KeyWord *string `json:"KeyWord,omitempty" xml:"KeyWord,omitempty"`
	// The page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries per page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The sort order. The results are sorted by creation time. Default value: desc. Valid values:
	//
	// - asc: Ascending.
	//
	// - desc: Descending.
	//
	// example:
	//
	// asc
	SortBy *string `json:"SortBy,omitempty" xml:"SortBy,omitempty"`
	// The template type. Valid values:
	//
	// - normal: Standard.
	//
	// - narrow-band: Narrowband HD.
	//
	// - audio-only: Audio-only.
	//
	// - origin: Original quality.
	//
	// example:
	//
	// normal
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The video codec. Valid values:
	//
	// - H.264
	//
	// - H.265
	//
	// example:
	//
	// H.264
	VideoCodec *string `json:"VideoCodec,omitempty" xml:"VideoCodec,omitempty"`
}

func (s ListLiveTranscodeTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListLiveTranscodeTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListLiveTranscodeTemplatesRequest) GetCategory() *string {
	return s.Category
}

func (s *ListLiveTranscodeTemplatesRequest) GetKeyWord() *string {
	return s.KeyWord
}

func (s *ListLiveTranscodeTemplatesRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *ListLiveTranscodeTemplatesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListLiveTranscodeTemplatesRequest) GetSortBy() *string {
	return s.SortBy
}

func (s *ListLiveTranscodeTemplatesRequest) GetType() *string {
	return s.Type
}

func (s *ListLiveTranscodeTemplatesRequest) GetVideoCodec() *string {
	return s.VideoCodec
}

func (s *ListLiveTranscodeTemplatesRequest) SetCategory(v string) *ListLiveTranscodeTemplatesRequest {
	s.Category = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) SetKeyWord(v string) *ListLiveTranscodeTemplatesRequest {
	s.KeyWord = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) SetPageNo(v int32) *ListLiveTranscodeTemplatesRequest {
	s.PageNo = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) SetPageSize(v int32) *ListLiveTranscodeTemplatesRequest {
	s.PageSize = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) SetSortBy(v string) *ListLiveTranscodeTemplatesRequest {
	s.SortBy = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) SetType(v string) *ListLiveTranscodeTemplatesRequest {
	s.Type = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) SetVideoCodec(v string) *ListLiveTranscodeTemplatesRequest {
	s.VideoCodec = &v
	return s
}

func (s *ListLiveTranscodeTemplatesRequest) Validate() error {
	return dara.Validate(s)
}
