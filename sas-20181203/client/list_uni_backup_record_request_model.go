// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListUniBackupRecordRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupRegionId(v string) *ListUniBackupRecordRequest
	GetBackupRegionId() *string
	SetCurrentPage(v int32) *ListUniBackupRecordRequest
	GetCurrentPage() *int32
	SetMachineRemark(v string) *ListUniBackupRecordRequest
	GetMachineRemark() *string
	SetPageSize(v int32) *ListUniBackupRecordRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListUniBackupRecordRequest
	GetResourceDirectoryAccountId() *int64
	SetState(v string) *ListUniBackupRecordRequest
	GetState() *string
}

type ListUniBackupRecordRequest struct {
	// The region where the anti-ransomware backup service is located.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	BackupRegionId *string `json:"BackupRegionId,omitempty" xml:"BackupRegionId,omitempty"`
	// The page number of the current page for a paged query. You can adjust the paging Settings to specify the page number. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The identification information of the server protected by the anti-ransomware policy that you want to query. You can enter the IP address or instance ID of the server.
	//
	// example:
	//
	// 1.1.XX.XX
	MachineRemark *string `json:"MachineRemark,omitempty" xml:"MachineRemark,omitempty"`
	// The maximum number of entries to return per page for a paged query. This parameter controls the paging behavior.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the Resource Directory folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The backup status. Valid values:
	//
	// - **completed**: Successful.
	//
	// - **error**: Failed.
	//
	// - **canceled**: Canceled.
	//
	// example:
	//
	// completed
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s ListUniBackupRecordRequest) String() string {
	return dara.Prettify(s)
}

func (s ListUniBackupRecordRequest) GoString() string {
	return s.String()
}

func (s *ListUniBackupRecordRequest) GetBackupRegionId() *string {
	return s.BackupRegionId
}

func (s *ListUniBackupRecordRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListUniBackupRecordRequest) GetMachineRemark() *string {
	return s.MachineRemark
}

func (s *ListUniBackupRecordRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListUniBackupRecordRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListUniBackupRecordRequest) GetState() *string {
	return s.State
}

func (s *ListUniBackupRecordRequest) SetBackupRegionId(v string) *ListUniBackupRecordRequest {
	s.BackupRegionId = &v
	return s
}

func (s *ListUniBackupRecordRequest) SetCurrentPage(v int32) *ListUniBackupRecordRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListUniBackupRecordRequest) SetMachineRemark(v string) *ListUniBackupRecordRequest {
	s.MachineRemark = &v
	return s
}

func (s *ListUniBackupRecordRequest) SetPageSize(v int32) *ListUniBackupRecordRequest {
	s.PageSize = &v
	return s
}

func (s *ListUniBackupRecordRequest) SetResourceDirectoryAccountId(v int64) *ListUniBackupRecordRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListUniBackupRecordRequest) SetState(v string) *ListUniBackupRecordRequest {
	s.State = &v
	return s
}

func (s *ListUniBackupRecordRequest) Validate() error {
	return dara.Validate(s)
}
