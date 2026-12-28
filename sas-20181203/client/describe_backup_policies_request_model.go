// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeBackupPoliciesRequest
	GetCurrentPage() *int32
	SetMachineRemark(v string) *DescribeBackupPoliciesRequest
	GetMachineRemark() *string
	SetName(v string) *DescribeBackupPoliciesRequest
	GetName() *string
	SetPageSize(v int32) *DescribeBackupPoliciesRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *DescribeBackupPoliciesRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v string) *DescribeBackupPoliciesRequest
	GetStatus() *string
}

type DescribeBackupPoliciesRequest struct {
	// The page number of the page to return. Default value: 1.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The identification information of the server protected by the anti-ransomware policy to query. You can enter the IP address or instance ID of the server.
	//
	// example:
	//
	// 1.1.XX.XX
	MachineRemark *string `json:"MachineRemark,omitempty" xml:"MachineRemark,omitempty"`
	// The name of the anti-ransomware mitigation policies to query.
	//
	// example:
	//
	// SecurityStrategy-20200303
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The number of backup policy items to return on each page when you configure the settings for paged queries. Default value: 10, which indicates that 10 mitigation policies are returned on each page.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder. The member accounts are Alibaba Cloud accounts.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The status of the anti-ransomware mitigation policies. Valid values:
	//
	// - **enabled**: The mitigation policy is manually enabled.
	//
	// - **disabled**: The mitigation policy is manually disabled. After the mitigation policy is disabled, running backup nodes are stopped.
	//
	// - **closed**: The mitigation policy is disabled by the system because the anti-ransomware capacity is exceeded.
	//
	// example:
	//
	// enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeBackupPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPoliciesRequest) GoString() string {
	return s.String()
}

func (s *DescribeBackupPoliciesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeBackupPoliciesRequest) GetMachineRemark() *string {
	return s.MachineRemark
}

func (s *DescribeBackupPoliciesRequest) GetName() *string {
	return s.Name
}

func (s *DescribeBackupPoliciesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeBackupPoliciesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBackupPoliciesRequest) GetStatus() *string {
	return s.Status
}

func (s *DescribeBackupPoliciesRequest) SetCurrentPage(v int32) *DescribeBackupPoliciesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeBackupPoliciesRequest) SetMachineRemark(v string) *DescribeBackupPoliciesRequest {
	s.MachineRemark = &v
	return s
}

func (s *DescribeBackupPoliciesRequest) SetName(v string) *DescribeBackupPoliciesRequest {
	s.Name = &v
	return s
}

func (s *DescribeBackupPoliciesRequest) SetPageSize(v int32) *DescribeBackupPoliciesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeBackupPoliciesRequest) SetResourceDirectoryAccountId(v int64) *DescribeBackupPoliciesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBackupPoliciesRequest) SetStatus(v string) *DescribeBackupPoliciesRequest {
	s.Status = &v
	return s
}

func (s *DescribeBackupPoliciesRequest) Validate() error {
	return dara.Validate(s)
}
