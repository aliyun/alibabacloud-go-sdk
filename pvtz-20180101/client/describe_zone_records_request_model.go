// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeZoneRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *DescribeZoneRecordsRequest
	GetKeyword() *string
	SetLang(v string) *DescribeZoneRecordsRequest
	GetLang() *string
	SetPageNumber(v int32) *DescribeZoneRecordsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeZoneRecordsRequest
	GetPageSize() *int32
	SetSearchMode(v string) *DescribeZoneRecordsRequest
	GetSearchMode() *string
	SetTag(v string) *DescribeZoneRecordsRequest
	GetTag() *string
	SetUserClientIp(v string) *DescribeZoneRecordsRequest
	GetUserClientIp() *string
	SetZoneId(v string) *DescribeZoneRecordsRequest
	GetZoneId() *string
}

type DescribeZoneRecordsRequest struct {
	// The keyword for the hostname record. The keyword is case-insensitive. You can set SearchMode to switch between fuzzy match and exact match. The default search mode is exact match.
	//
	// example:
	//
	// test
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The language of the response. Valid values:
	//
	// - zh: Chinese
	//
	// - en: English
	//
	// Default value: en.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Settings for paging in a paged query: the page number. The starting value is 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// Settings for paging in a paged query: the data volume per page. Maximum value: 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The search mode. Valid values:
	//
	// - **LIKE**: fuzzy match
	//
	// - **EXACT**: exact match (default)
	//
	// This parameter takes effect only on the Keyword field.
	//
	// example:
	//
	// EXACT
	SearchMode *string `json:"SearchMode,omitempty" xml:"SearchMode,omitempty"`
	// The tag. Valid values:
	//
	// - ecs: Queries the ECS hostname records synchronized to the current zone.
	//
	// - Empty: Queries the DNS records of the current zone.
	//
	// example:
	//
	// ecs
	Tag *string `json:"Tag,omitempty" xml:"Tag,omitempty"`
	// The IP address of the client.
	//
	// example:
	//
	// 127.0.XX.XX
	UserClientIp *string `json:"UserClientIp,omitempty" xml:"UserClientIp,omitempty"`
	// The zone ID, which is the unique identifier of the zone.
	//
	// This parameter is required.
	//
	// example:
	//
	// a96d70eb4ab8ef01503dc5486914****
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeZoneRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneRecordsRequest) GoString() string {
	return s.String()
}

func (s *DescribeZoneRecordsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *DescribeZoneRecordsRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeZoneRecordsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeZoneRecordsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeZoneRecordsRequest) GetSearchMode() *string {
	return s.SearchMode
}

func (s *DescribeZoneRecordsRequest) GetTag() *string {
	return s.Tag
}

func (s *DescribeZoneRecordsRequest) GetUserClientIp() *string {
	return s.UserClientIp
}

func (s *DescribeZoneRecordsRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeZoneRecordsRequest) SetKeyword(v string) *DescribeZoneRecordsRequest {
	s.Keyword = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetLang(v string) *DescribeZoneRecordsRequest {
	s.Lang = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetPageNumber(v int32) *DescribeZoneRecordsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetPageSize(v int32) *DescribeZoneRecordsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetSearchMode(v string) *DescribeZoneRecordsRequest {
	s.SearchMode = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetTag(v string) *DescribeZoneRecordsRequest {
	s.Tag = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetUserClientIp(v string) *DescribeZoneRecordsRequest {
	s.UserClientIp = &v
	return s
}

func (s *DescribeZoneRecordsRequest) SetZoneId(v string) *DescribeZoneRecordsRequest {
	s.ZoneId = &v
	return s
}

func (s *DescribeZoneRecordsRequest) Validate() error {
	return dara.Validate(s)
}
