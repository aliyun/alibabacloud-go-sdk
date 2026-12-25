// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUniBackupPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *DescribeUniBackupPoliciesRequest
	GetCurrentPage() *int32
	SetPageSize(v int32) *DescribeUniBackupPoliciesRequest
	GetPageSize() *int32
	SetPolicyName(v string) *DescribeUniBackupPoliciesRequest
	GetPolicyName() *string
	SetResourceDirectoryAccountId(v int64) *DescribeUniBackupPoliciesRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeUniBackupPoliciesRequest struct {
	// The number of the page to return. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of entries to return on each page during paging. In a paged query, the default value is 20. If this parameter is left empty, 20 entries are returned by default.
	//
	// > Specify a value for this parameter.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The name of the database anti-ransomware backup policy.
	//
	// example:
	//
	// auto_oracle_Hpm
	PolicyName *string `json:"PolicyName,omitempty" xml:"PolicyName,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeUniBackupPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUniBackupPoliciesRequest) GoString() string {
	return s.String()
}

func (s *DescribeUniBackupPoliciesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeUniBackupPoliciesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeUniBackupPoliciesRequest) GetPolicyName() *string {
	return s.PolicyName
}

func (s *DescribeUniBackupPoliciesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUniBackupPoliciesRequest) SetCurrentPage(v int32) *DescribeUniBackupPoliciesRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeUniBackupPoliciesRequest) SetPageSize(v int32) *DescribeUniBackupPoliciesRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeUniBackupPoliciesRequest) SetPolicyName(v string) *DescribeUniBackupPoliciesRequest {
	s.PolicyName = &v
	return s
}

func (s *DescribeUniBackupPoliciesRequest) SetResourceDirectoryAccountId(v int64) *DescribeUniBackupPoliciesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUniBackupPoliciesRequest) Validate() error {
	return dara.Validate(s)
}
