// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRestoreJobsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeRestoreJobsRequest
	GetCurrentPage() *int32
	SetMachineRemark(v string) *DescribeRestoreJobsRequest
	GetMachineRemark() *string
	SetPageSize(v int32) *DescribeRestoreJobsRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeRestoreJobsRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v string) *DescribeRestoreJobsRequest
	GetStatus() *string
}

type DescribeRestoreJobsRequest struct {
	// The page number of the page to return. Default value: **1**.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The identifier of the server on which the anti-ransomware restoration task is executed, such as the server IP address or server name.
	//
	// example:
	//
	// 1.1.XX.XX
	MachineRemark *string `json:"MachineRemark,omitempty" xml:"MachineRemark,omitempty"`
	// The number of restoration tasks to return per page in a paging query. Default value: **10**, which indicates that 10 restoration tasks are displayed on each page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// > You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The restoration status. Valid values:
	//
	// - **RUNNING**: The restoration task is running.
	//
	// - **COMPLETE**: The restoration task is completed.
	//
	// - **FAILED**: The restoration task failed.
	//
	// - **CANCELING**: The restoration task is being canceled.
	//
	// - **CANCELED**: The restoration task is canceled.
	//
	// - **PARTIAL_COMPLETE**: The restoration task is partially completed.
	//
	// - **CREATED**: The restoration task is created but not started.
	//
	// - **EXPIRED**: The restoration task is not updated.
	//
	// - **QUEUED**: The restoration task is queued for startup.
	//
	// - **CLIENT_DELETED**: The anti-ransomware client is deleted, and the task failed.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeRestoreJobsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRestoreJobsRequest) GoString() string {
	return s.String()
}

func (s *DescribeRestoreJobsRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeRestoreJobsRequest) GetMachineRemark() *string {
	return s.MachineRemark
}

func (s *DescribeRestoreJobsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeRestoreJobsRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeRestoreJobsRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeRestoreJobsRequest) SetCurrentPage(v int32) *DescribeRestoreJobsRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeRestoreJobsRequest) SetMachineRemark(v string) *DescribeRestoreJobsRequest {
	s.MachineRemark = &v
	return s
}

func (s *DescribeRestoreJobsRequest) SetPageSize(v int32) *DescribeRestoreJobsRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeRestoreJobsRequest) SetResourceDirectoryAccountId(v int64) *DescribeRestoreJobsRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeRestoreJobsRequest) SetStatus(v string) *DescribeRestoreJobsRequest {
	s.Status = &v
	return s
}

func (s *DescribeRestoreJobsRequest) Validate() error {
	return dara.Validate(s)
}
