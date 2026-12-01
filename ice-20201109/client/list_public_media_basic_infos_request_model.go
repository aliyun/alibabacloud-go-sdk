// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPublicMediaBasicInfosRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessType(v string) *ListPublicMediaBasicInfosRequest
	GetBusinessType() *string
	SetIncludeFileBasicInfo(v bool) *ListPublicMediaBasicInfosRequest
	GetIncludeFileBasicInfo() *bool
	SetMaxResults(v int32) *ListPublicMediaBasicInfosRequest
	GetMaxResults() *int32
	SetMediaTagId(v string) *ListPublicMediaBasicInfosRequest
	GetMediaTagId() *string
	SetNextToken(v string) *ListPublicMediaBasicInfosRequest
	GetNextToken() *string
	SetPageNo(v int32) *ListPublicMediaBasicInfosRequest
	GetPageNo() *int32
	SetPageSize(v int32) *ListPublicMediaBasicInfosRequest
	GetPageSize() *int32
}

type ListPublicMediaBasicInfosRequest struct {
	// The business type of the media asset. Valid values:
	//
	// - sticker: sticker
	//
	// - bgm: background music
	//
	// - bgi: background image
	//
	// example:
	//
	// sticker
	BusinessType *string `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// Specifies whether to include basic file information in the response.
	//
	// example:
	//
	// true
	IncludeFileBasicInfo *bool `json:"IncludeFileBasicInfo,omitempty" xml:"IncludeFileBasicInfo,omitempty"`
	// The maximum number of entries to return for a single request.
	//
	// Maximum value: 100. Default value: 10.
	//
	// example:
	//
	// 5
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The media asset tag. The system matches media assets based on this mediaTagId and returns all media assets that contain this tag. Valid values:
	//
	// - sticker: stickers
	//
	//   - sticker-atmosphere: atmosphere
	//
	//   - sticker-bubble: bubble
	//
	//   - sticker-cute: cute
	//
	//   - sticker-daily: daily
	//
	//   - sticker-expression: expression
	//
	//   - sticker-gif: GIF
	//
	// - bgm: background music
	//
	//   - bgm-romantic: romantic
	//
	//   - bgm-cuisine: cuisine
	//
	//   - bgm-chinese-style: Chinese style
	//
	//   - bgm-upbeat: upbeat
	//
	//   - bgm-dynamic: dynamic
	//
	//   - bgm-relaxing: relaxing
	//
	//   - bgm-quirky: quirky
	//
	//   - bgm-beauty: fashion and beauty
	//
	// - bgi: background images
	//
	//   - bgi-grad: gradient background
	//
	//   - bgi-solid: solid color background
	//
	//   - bgi-pic: image background
	//
	// example:
	//
	// sticker-atmosphere
	MediaTagId *string `json:"MediaTagId,omitempty" xml:"MediaTagId,omitempty"`
	// The token that indicates the position from which the next query starts. An empty value indicates that all data has been read.
	//
	// example:
	//
	// pSa1SQ0wCe5pzVrQ6mWZEw==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The current page number. Default value: 1.
	//
	// example:
	//
	// 1
	PageNo *int32 `json:"PageNo,omitempty" xml:"PageNo,omitempty"`
	// The number of entries to return on each page. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListPublicMediaBasicInfosRequest) String() string {
	return dara.Prettify(s)
}

func (s ListPublicMediaBasicInfosRequest) GoString() string {
	return s.String()
}

func (s *ListPublicMediaBasicInfosRequest) GetBusinessType() *string {
	return s.BusinessType
}

func (s *ListPublicMediaBasicInfosRequest) GetIncludeFileBasicInfo() *bool {
	return s.IncludeFileBasicInfo
}

func (s *ListPublicMediaBasicInfosRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPublicMediaBasicInfosRequest) GetMediaTagId() *string {
	return s.MediaTagId
}

func (s *ListPublicMediaBasicInfosRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPublicMediaBasicInfosRequest) GetPageNo() *int32 {
	return s.PageNo
}

func (s *ListPublicMediaBasicInfosRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListPublicMediaBasicInfosRequest) SetBusinessType(v string) *ListPublicMediaBasicInfosRequest {
	s.BusinessType = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) SetIncludeFileBasicInfo(v bool) *ListPublicMediaBasicInfosRequest {
	s.IncludeFileBasicInfo = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) SetMaxResults(v int32) *ListPublicMediaBasicInfosRequest {
	s.MaxResults = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) SetMediaTagId(v string) *ListPublicMediaBasicInfosRequest {
	s.MediaTagId = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) SetNextToken(v string) *ListPublicMediaBasicInfosRequest {
	s.NextToken = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) SetPageNo(v int32) *ListPublicMediaBasicInfosRequest {
	s.PageNo = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) SetPageSize(v int32) *ListPublicMediaBasicInfosRequest {
	s.PageSize = &v
	return s
}

func (s *ListPublicMediaBasicInfosRequest) Validate() error {
	return dara.Validate(s)
}
