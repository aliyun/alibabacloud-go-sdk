// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasApplicationsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApplicationName(v string) *DescribeSasApplicationsRequest
	GetApplicationName() *string
	SetExcludeHasIpTask(v bool) *DescribeSasApplicationsRequest
	GetExcludeHasIpTask() *bool
	SetMaxResults(v int32) *DescribeSasApplicationsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *DescribeSasApplicationsRequest
	GetNextToken() *string
	SetPageNumber(v int64) *DescribeSasApplicationsRequest
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeSasApplicationsRequest
	GetPageSize() *int64
	SetProtectionMode(v string) *DescribeSasApplicationsRequest
	GetProtectionMode() *string
	SetProtectionSwitch(v bool) *DescribeSasApplicationsRequest
	GetProtectionSwitch() *bool
	SetRaspType(v string) *DescribeSasApplicationsRequest
	GetRaspType() *string
	SetSortField(v string) *DescribeSasApplicationsRequest
	GetSortField() *string
	SetSortOrder(v string) *DescribeSasApplicationsRequest
	GetSortOrder() *string
}

type DescribeSasApplicationsRequest struct {
	// The name of the application group.
	//
	// example:
	//
	// open-iam
	ApplicationName *string `json:"ApplicationName,omitempty" xml:"ApplicationName,omitempty"`
	// Specifies whether to exclude application groups that have IP tasks. When determining whether an IP task exists, the access mode and rule enabling status are not distinguished. Valid values:
	//
	// - true: Exclude.
	//
	// - false: Do not exclude.
	ExcludeHasIpTask *bool `json:"ExcludeHasIpTask,omitempty" xml:"ExcludeHasIpTask,omitempty"`
	// A compatibility parameter. Specifying this parameter does not affect pagination or the number of returned entries. Pagination is controlled by PageNumber and PageSize.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// A compatibility parameter. This parameter does not take effect.
	//
	// example:
	//
	// null
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of application groups to return on each page. Valid values: 1 to 100. Default value: 10.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The protection pattern. Valid values:
	//
	// - monitor: Monitoring.
	//
	// - block: Blocking.
	//
	// example:
	//
	// block
	ProtectionMode *string `json:"ProtectionMode,omitempty" xml:"ProtectionMode,omitempty"`
	// The protection status. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// false
	ProtectionSwitch *bool `json:"ProtectionSwitch,omitempty" xml:"ProtectionSwitch,omitempty"`
	// The application language.
	//
	// example:
	//
	// php
	RaspType *string `json:"RaspType,omitempty" xml:"RaspType,omitempty"`
	// The sort field. Valid values:
	//
	// - authorizedProcess: The number of authorized processes.
	//
	// - accessedProcess: The number of accessed processes.
	//
	// - attackCount: The attack statistics.
	//
	// The number of processes is counted based on active instances. The attack statistics indicate the number of alerts in the last 30 days. If this parameter is not specified, the application groups are sorted in descending order of creation time, with the most recently created application groups displayed first. If a sort field is specified, a maximum of 10,000 matched application groups are sorted and paginated.
	//
	// example:
	//
	// attackCount
	SortField *string `json:"SortField,omitempty" xml:"SortField,omitempty"`
	// The sort order. Valid values:
	//
	// - asc: Ascending order.
	//
	// - desc: Descending order.
	//
	// Default value: desc.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
}

func (s DescribeSasApplicationsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasApplicationsRequest) GoString() string {
	return s.String()
}

func (s *DescribeSasApplicationsRequest) GetApplicationName() *string {
	return s.ApplicationName
}

func (s *DescribeSasApplicationsRequest) GetExcludeHasIpTask() *bool {
	return s.ExcludeHasIpTask
}

func (s *DescribeSasApplicationsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *DescribeSasApplicationsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSasApplicationsRequest) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeSasApplicationsRequest) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeSasApplicationsRequest) GetProtectionMode() *string {
	return s.ProtectionMode
}

func (s *DescribeSasApplicationsRequest) GetProtectionSwitch() *bool {
	return s.ProtectionSwitch
}

func (s *DescribeSasApplicationsRequest) GetRaspType() *string {
	return s.RaspType
}

func (s *DescribeSasApplicationsRequest) GetSortField() *string {
	return s.SortField
}

func (s *DescribeSasApplicationsRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *DescribeSasApplicationsRequest) SetApplicationName(v string) *DescribeSasApplicationsRequest {
	s.ApplicationName = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetExcludeHasIpTask(v bool) *DescribeSasApplicationsRequest {
	s.ExcludeHasIpTask = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetMaxResults(v int32) *DescribeSasApplicationsRequest {
	s.MaxResults = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetNextToken(v string) *DescribeSasApplicationsRequest {
	s.NextToken = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetPageNumber(v int64) *DescribeSasApplicationsRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetPageSize(v int64) *DescribeSasApplicationsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetProtectionMode(v string) *DescribeSasApplicationsRequest {
	s.ProtectionMode = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetProtectionSwitch(v bool) *DescribeSasApplicationsRequest {
	s.ProtectionSwitch = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetRaspType(v string) *DescribeSasApplicationsRequest {
	s.RaspType = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetSortField(v string) *DescribeSasApplicationsRequest {
	s.SortField = &v
	return s
}

func (s *DescribeSasApplicationsRequest) SetSortOrder(v string) *DescribeSasApplicationsRequest {
	s.SortOrder = &v
	return s
}

func (s *DescribeSasApplicationsRequest) Validate() error {
	return dara.Validate(s)
}
