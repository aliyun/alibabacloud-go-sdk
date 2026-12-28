// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAffectedAssetsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrent(v string) *DescribeAffectedAssetsRequest
	GetCurrent() *string
	SetLevels(v string) *DescribeAffectedAssetsRequest
	GetLevels() *string
	SetPageSize(v string) *DescribeAffectedAssetsRequest
	GetPageSize() *string
	SetResourceDirectoryAccountId(v int64) *DescribeAffectedAssetsRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeAffectedAssetsRequest struct {
	// The current page number.
	//
	// example:
	//
	// 1
	Current *string `json:"Current,omitempty" xml:"Current,omitempty"`
	// The urgency levels. Separate multiple values with commas. Valid values:
	//
	// - serious: Urgent.
	//
	// - suspicious: Suspicious.
	//
	// - remind: Reminder.
	//
	// example:
	//
	// serious,suspicious,remind
	Levels *string `json:"Levels,omitempty" xml:"Levels,omitempty"`
	// Specifies the maximum number of entries to return on each page for a paged query. Default value: 20. If this parameter is left empty, 20 entries are returned by default. Specify a value for this paging parameter.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeAffectedAssetsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAffectedAssetsRequest) GoString() string {
	return s.String()
}

func (s *DescribeAffectedAssetsRequest) GetCurrent() *string {
	return s.Current
}

func (s *DescribeAffectedAssetsRequest) GetLevels() *string {
	return s.Levels
}

func (s *DescribeAffectedAssetsRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *DescribeAffectedAssetsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeAffectedAssetsRequest) SetCurrent(v string) *DescribeAffectedAssetsRequest {
	s.Current = &v
	return s
}

func (s *DescribeAffectedAssetsRequest) SetLevels(v string) *DescribeAffectedAssetsRequest {
	s.Levels = &v
	return s
}

func (s *DescribeAffectedAssetsRequest) SetPageSize(v string) *DescribeAffectedAssetsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAffectedAssetsRequest) SetResourceDirectoryAccountId(v int64) *DescribeAffectedAssetsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeAffectedAssetsRequest) Validate() error {
	return dara.Validate(s)
}
