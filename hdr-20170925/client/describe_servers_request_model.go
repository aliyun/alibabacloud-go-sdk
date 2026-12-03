// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeServersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeServersRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeServersRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeServersRequest
	GetSecurityToken() *string
	SetServerIds(v string) *DescribeServersRequest
	GetServerIds() *string
	SetSitePairId(v string) *DescribeServersRequest
	GetSitePairId() *string
}

type DescribeServersRequest struct {
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize      *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The IDs of the protected servers.
	//
	// example:
	//
	// "[\"sr-0005qxusucbi38lqfc2q\",\"sr-0005qxusucbi38lqfc2r\"]"
	ServerIds *string `json:"ServerIds,omitempty" xml:"ServerIds,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-0007rvzart0u501t4e5r
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DescribeServersRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeServersRequest) GoString() string {
	return s.String()
}

func (s *DescribeServersRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeServersRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeServersRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeServersRequest) GetServerIds() *string {
	return s.ServerIds
}

func (s *DescribeServersRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeServersRequest) SetPageNumber(v int32) *DescribeServersRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeServersRequest) SetPageSize(v int32) *DescribeServersRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeServersRequest) SetSecurityToken(v string) *DescribeServersRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeServersRequest) SetServerIds(v string) *DescribeServersRequest {
	s.ServerIds = &v
	return s
}

func (s *DescribeServersRequest) SetSitePairId(v string) *DescribeServersRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeServersRequest) Validate() error {
	return dara.Validate(s)
}
