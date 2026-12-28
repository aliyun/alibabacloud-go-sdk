// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeBackupPolicyVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *UpgradeBackupPolicyVersionRequest
	GetId() *int64
	SetResourceDirectoryAccountId(v int64) *UpgradeBackupPolicyVersionRequest
	GetResourceDirectoryAccountId() *int64
}

type UpgradeBackupPolicyVersionRequest struct {
	// The ID of the anti-ransomware mitigation policies.
	//
	// > You can invoke the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to obtain this parameter.
	//
	// Only a policy ID whose PolicyVersion is 1.0.0 and UpgradeStatus is NotUpgraded is supported. Otherwise, the API returns an InvalidParam fault.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UpgradeBackupPolicyVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeBackupPolicyVersionRequest) GoString() string {
	return s.String()
}

func (s *UpgradeBackupPolicyVersionRequest) GetId() *int64 {
	return s.Id
}

func (s *UpgradeBackupPolicyVersionRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpgradeBackupPolicyVersionRequest) SetId(v int64) *UpgradeBackupPolicyVersionRequest {
	s.Id = &v
	return s
}

func (s *UpgradeBackupPolicyVersionRequest) SetResourceDirectoryAccountId(v int64) *UpgradeBackupPolicyVersionRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpgradeBackupPolicyVersionRequest) Validate() error {
	return dara.Validate(s)
}
