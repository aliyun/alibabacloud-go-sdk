// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckConfigsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListCheckConfigsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCheckConfigsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListCheckConfigsRequest
	GetResourceDirectoryAccountId() *int64
	SetStrategyName(v string) *ListCheckConfigsRequest
	GetStrategyName() *string
	SetType(v string) *ListCheckConfigsRequest
	GetType() *string
}

type ListCheckConfigsRequest struct {
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The maximum number of entries to return on each page during a paged query. This parameter specifies the paging size.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The policy name.
	//
	// example:
	//
	// Default policy
	StrategyName *string `json:"StrategyName,omitempty" xml:"StrategyName,omitempty"`
	// Do not specify this parameter.
	//
	// example:
	//
	// user
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListCheckConfigsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCheckConfigsRequest) GoString() string {
	return s.String()
}

func (s *ListCheckConfigsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCheckConfigsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckConfigsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCheckConfigsRequest) GetStrategyName() *string {
	return s.StrategyName
}

func (s *ListCheckConfigsRequest) GetType() *string {
	return s.Type
}

func (s *ListCheckConfigsRequest) SetPageNumber(v int32) *ListCheckConfigsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCheckConfigsRequest) SetPageSize(v int32) *ListCheckConfigsRequest {
	s.PageSize = &v
	return s
}

func (s *ListCheckConfigsRequest) SetResourceDirectoryAccountId(v int64) *ListCheckConfigsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCheckConfigsRequest) SetStrategyName(v string) *ListCheckConfigsRequest {
	s.StrategyName = &v
	return s
}

func (s *ListCheckConfigsRequest) SetType(v string) *ListCheckConfigsRequest {
	s.Type = &v
	return s
}

func (s *ListCheckConfigsRequest) Validate() error {
	return dara.Validate(s)
}
