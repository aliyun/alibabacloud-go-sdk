// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyPortItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribePropertyPortItemRequest
	GetCurrentPage() *int32
	SetForceFlush(v bool) *DescribePropertyPortItemRequest
	GetForceFlush() *bool
	SetPageSize(v int32) *DescribePropertyPortItemRequest
	GetPageSize() *int32
	SetPort(v string) *DescribePropertyPortItemRequest
	GetPort() *string
	SetResourceDirectoryAccountId(v int64) *DescribePropertyPortItemRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribePropertyPortItemRequest struct {
	CurrentPage                *int32  `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	ForceFlush                 *bool   `json:"ForceFlush,omitempty" xml:"ForceFlush,omitempty"`
	PageSize                   *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	Port                       *string `json:"Port,omitempty" xml:"Port,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribePropertyPortItemRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyPortItemRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyPortItemRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribePropertyPortItemRequest) GetForceFlush() *bool {
	return s.ForceFlush
}

func (s *DescribePropertyPortItemRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribePropertyPortItemRequest) GetPort() *string {
	return s.Port
}

func (s *DescribePropertyPortItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyPortItemRequest) SetCurrentPage(v int32) *DescribePropertyPortItemRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribePropertyPortItemRequest) SetForceFlush(v bool) *DescribePropertyPortItemRequest {
	s.ForceFlush = &v
	return s
}

func (s *DescribePropertyPortItemRequest) SetPageSize(v int32) *DescribePropertyPortItemRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePropertyPortItemRequest) SetPort(v string) *DescribePropertyPortItemRequest {
	s.Port = &v
	return s
}

func (s *DescribePropertyPortItemRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyPortItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyPortItemRequest) Validate() error {
	return dara.Validate(s)
}
