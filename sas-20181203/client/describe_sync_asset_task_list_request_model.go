// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSyncAssetTaskListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeSyncAssetTaskListRequest
	GetCurrentPage() *int32
	SetEndTime(v int64) *DescribeSyncAssetTaskListRequest
	GetEndTime() *int64
	SetPageSize(v int32) *DescribeSyncAssetTaskListRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeSyncAssetTaskListRequest
	GetResourceDirectoryAccountId() *int64
	SetStartTime(v int64) *DescribeSyncAssetTaskListRequest
	GetStartTime() *int64
	SetTaskName(v string) *DescribeSyncAssetTaskListRequest
	GetTaskName() *string
}

type DescribeSyncAssetTaskListRequest struct {
	// Specifies the page number of the returned page. Default value: 1.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end timestamp of the IDC scan task to query. Unit: milliseconds.
	//
	// example:
	//
	// 1662430077000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// Specifies the maximum number of entries to return on each page during paging for a paged query. Default value: 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for PageSize.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The start timestamp of the IDC scan task to query. Unit: milliseconds.
	//
	// example:
	//
	// 1652063828796
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The task name.
	//
	// example:
	//
	// IDC_PROBE_SCAN***
	TaskName *string `json:"TaskName,omitempty" xml:"TaskName,omitempty"`
}

func (s DescribeSyncAssetTaskListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSyncAssetTaskListRequest) GoString() string {
	return s.String()
}

func (s *DescribeSyncAssetTaskListRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeSyncAssetTaskListRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeSyncAssetTaskListRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeSyncAssetTaskListRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeSyncAssetTaskListRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeSyncAssetTaskListRequest) GetTaskName() *string {
	return s.TaskName
}

func (s *DescribeSyncAssetTaskListRequest) SetCurrentPage(v int32) *DescribeSyncAssetTaskListRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeSyncAssetTaskListRequest) SetEndTime(v int64) *DescribeSyncAssetTaskListRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeSyncAssetTaskListRequest) SetPageSize(v int32) *DescribeSyncAssetTaskListRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeSyncAssetTaskListRequest) SetResourceDirectoryAccountId(v int64) *DescribeSyncAssetTaskListRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeSyncAssetTaskListRequest) SetStartTime(v int64) *DescribeSyncAssetTaskListRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeSyncAssetTaskListRequest) SetTaskName(v string) *DescribeSyncAssetTaskListRequest {
	s.TaskName = &v
	return s
}

func (s *DescribeSyncAssetTaskListRequest) Validate() error {
	return dara.Validate(s)
}
