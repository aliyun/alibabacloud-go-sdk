// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVirusScanMachineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListVirusScanMachineRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *ListVirusScanMachineRequest
	GetPageSize() *int32
	SetRemark(v string) *ListVirusScanMachineRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *ListVirusScanMachineRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *ListVirusScanMachineRequest
	GetUuid() *string
}

type ListVirusScanMachineRequest struct {
	// The page number of the current page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The number of entries to display on the current page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The asset information to query, such as the asset name or IP address.
	//
	// example:
	//
	// 192.168.1****
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the asset instance.
	//
	// example:
	//
	// 7cc91747-2845-40d4-bb69-c077597f****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListVirusScanMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVirusScanMachineRequest) GoString() string {
	return s.String()
}

func (s *ListVirusScanMachineRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListVirusScanMachineRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVirusScanMachineRequest) GetRemark() *string {
	return s.Remark
}

func (s *ListVirusScanMachineRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListVirusScanMachineRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListVirusScanMachineRequest) SetCurrentPage(v int32) *ListVirusScanMachineRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListVirusScanMachineRequest) SetPageSize(v int32) *ListVirusScanMachineRequest {
	s.PageSize = &v
	return s
}

func (s *ListVirusScanMachineRequest) SetRemark(v string) *ListVirusScanMachineRequest {
	s.Remark = &v
	return s
}

func (s *ListVirusScanMachineRequest) SetResourceDirectoryAccountId(v int64) *ListVirusScanMachineRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListVirusScanMachineRequest) SetUuid(v string) *ListVirusScanMachineRequest {
	s.Uuid = &v
	return s
}

func (s *ListVirusScanMachineRequest) Validate() error {
	return dara.Validate(s)
}
