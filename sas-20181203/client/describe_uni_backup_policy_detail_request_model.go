// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeUniBackupPolicyDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPolicyId(v string) *DescribeUniBackupPolicyDetailRequest
	GetPolicyId() *string
	SetResourceDirectoryAccountId(v int64) *DescribeUniBackupPolicyDetailRequest
	GetResourceDirectoryAccountId() *int64
}

type DescribeUniBackupPolicyDetailRequest struct {
	// The ID of the database anti-ransomware backup policy.
	//
	// > You can call the [DescribeUniBackupPolicies](~~DescribeUniBackupPolicies~~) operation to obtain this parameter.
	//
	// If DescribeUniBackupPolicies returns an empty list, activate the anti-ransomware feature of Security Center first. Make sure that the Security Center agent is installed on the ECS instance and the database is discovered. Then, call CreateUniBackupPolicy to create a backup policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	PolicyId *string `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s DescribeUniBackupPolicyDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeUniBackupPolicyDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribeUniBackupPolicyDetailRequest) GetPolicyId() *string {
	return s.PolicyId
}

func (s *DescribeUniBackupPolicyDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribeUniBackupPolicyDetailRequest) SetPolicyId(v string) *DescribeUniBackupPolicyDetailRequest {
	s.PolicyId = &v
	return s
}

func (s *DescribeUniBackupPolicyDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribeUniBackupPolicyDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribeUniBackupPolicyDetailRequest) Validate() error {
	return dara.Validate(s)
}
