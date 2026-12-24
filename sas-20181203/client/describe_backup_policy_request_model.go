// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeBackupPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DescribeBackupPolicyRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *DescribeBackupPolicyRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeBackupPolicyRequest struct {
	// The ID of the anti-ransomware backup policy.
	//
	// >You can call the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 51880
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member account in the resource directory (Alibaba Cloud account).
	//
	// >You can call the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeBackupPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeBackupPolicyRequest) GoString() string {
	return s.String()
}

func (s *DescribeBackupPolicyRequest) GetId() *int64 {
	return s.Id
}

func (s *DescribeBackupPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeBackupPolicyRequest) SetId(v int64) *DescribeBackupPolicyRequest {
	s.Id = &v
	return s
}

func (s *DescribeBackupPolicyRequest) SetResourceDirectoryAccountId(v int64) *DescribeBackupPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeBackupPolicyRequest) Validate() error {
	return dara.Validate(s)
}
