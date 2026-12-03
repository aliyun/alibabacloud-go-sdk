// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInfrastructuresRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *DescribeInfrastructuresRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeInfrastructuresRequest
	GetPageSize() *int32
	SetSecurityToken(v string) *DescribeInfrastructuresRequest
	GetSecurityToken() *string
	SetSiteId(v string) *DescribeInfrastructuresRequest
	GetSiteId() *string
}

type DescribeInfrastructuresRequest struct {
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
	// The site ID.
	//
	// example:
	//
	// si-0005btelnqjwguycypba
	SiteId *string `json:"SiteId,omitempty" xml:"SiteId,omitempty"`
}

func (s DescribeInfrastructuresRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeInfrastructuresRequest) GoString() string {
	return s.String()
}

func (s *DescribeInfrastructuresRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeInfrastructuresRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeInfrastructuresRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeInfrastructuresRequest) GetSiteId() *string {
	return s.SiteId
}

func (s *DescribeInfrastructuresRequest) SetPageNumber(v int32) *DescribeInfrastructuresRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeInfrastructuresRequest) SetPageSize(v int32) *DescribeInfrastructuresRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeInfrastructuresRequest) SetSecurityToken(v string) *DescribeInfrastructuresRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeInfrastructuresRequest) SetSiteId(v string) *DescribeInfrastructuresRequest {
	s.SiteId = &v
	return s
}

func (s *DescribeInfrastructuresRequest) Validate() error {
	return dara.Validate(s)
}
