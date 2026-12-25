// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyUserItemRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribePropertyUserItemRequest
	GetCurrentPage() *int32
	SetForceFlush(v bool) *DescribePropertyUserItemRequest
	GetForceFlush() *bool
	SetPageSize(v int32) *DescribePropertyUserItemRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribePropertyUserItemRequest
	GetResourceDirectoryAccountId() *int64
	SetUser(v string) *DescribePropertyUserItemRequest
	GetUser() *string
}

type DescribePropertyUserItemRequest struct {
	CurrentPage                *int32  `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	ForceFlush                 *bool   `json:"ForceFlush,omitempty" xml:"ForceFlush,omitempty"`
	PageSize                   *int32  `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	User                       *string `json:"User,omitempty" xml:"User,omitempty"`
}

func (s DescribePropertyUserItemRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyUserItemRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyUserItemRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribePropertyUserItemRequest) GetForceFlush() *bool {
	return s.ForceFlush
}

func (s *DescribePropertyUserItemRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribePropertyUserItemRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyUserItemRequest) GetUser() *string {
	return s.User
}

func (s *DescribePropertyUserItemRequest) SetCurrentPage(v int32) *DescribePropertyUserItemRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribePropertyUserItemRequest) SetForceFlush(v bool) *DescribePropertyUserItemRequest {
	s.ForceFlush = &v
	return s
}

func (s *DescribePropertyUserItemRequest) SetPageSize(v int32) *DescribePropertyUserItemRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePropertyUserItemRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyUserItemRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyUserItemRequest) SetUser(v string) *DescribePropertyUserItemRequest {
	s.User = &v
	return s
}

func (s *DescribePropertyUserItemRequest) Validate() error {
	return dara.Validate(s)
}
