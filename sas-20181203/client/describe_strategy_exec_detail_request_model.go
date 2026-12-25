// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStrategyExecDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeStrategyExecDetailRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeStrategyExecDetailRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeStrategyExecDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceIp(v string) *DescribeStrategyExecDetailRequest
	GetSourceIp() *string
	SetStrategyId(v int32) *DescribeStrategyExecDetailRequest
	GetStrategyId() *int32
}

type DescribeStrategyExecDetailRequest struct {
	// The number of the page to return. Default value: **1**, which indicates that the first page is returned.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the number of baseline check results to return on each page when you configure the Settings for a paged query. Default value: **10**, which indicates that 10 baseline check results are returned on each page.
	//
	// example:
	//
	// 10
	PageSize                   *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The source IP address.
	//
	// example:
	//
	// 1.2.XX.XX
	SourceIp *string `json:"SourceIp,omitempty" xml:"SourceIp,omitempty"`
	// The ID of the baseline check policy.
	//
	// > Call the [DescribeStrategy](~~DescribeStrategy~~) operation to query this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8437592
	StrategyId *int32 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
}

func (s DescribeStrategyExecDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeStrategyExecDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribeStrategyExecDetailRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeStrategyExecDetailRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeStrategyExecDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeStrategyExecDetailRequest) GetSourceIp() *string {
	return s.SourceIp
}

func (s *DescribeStrategyExecDetailRequest) GetStrategyId() *int32 {
	return s.StrategyId
}

func (s *DescribeStrategyExecDetailRequest) SetCurrentPage(v int32) *DescribeStrategyExecDetailRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeStrategyExecDetailRequest) SetPageSize(v int32) *DescribeStrategyExecDetailRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeStrategyExecDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribeStrategyExecDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeStrategyExecDetailRequest) SetSourceIp(v string) *DescribeStrategyExecDetailRequest {
	s.SourceIp = &v
	return s
}

func (s *DescribeStrategyExecDetailRequest) SetStrategyId(v int32) *DescribeStrategyExecDetailRequest {
	s.StrategyId = &v
	return s
}

func (s *DescribeStrategyExecDetailRequest) Validate() error {
	return dara.Validate(s)
}
