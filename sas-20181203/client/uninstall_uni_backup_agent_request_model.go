// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUninstallUniBackupAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPolicyId(v int64) *UninstallUniBackupAgentRequest
	GetPolicyId() *int64
	SetResourceDirectoryAccountId(v int64) *UninstallUniBackupAgentRequest
	GetResourceDirectoryAccountId() *int64
}

type UninstallUniBackupAgentRequest struct {
	// The ID of the database anti-ransomware backup policy.
	//
	// >You can call the [DescribeUniBackupPolicies](~~DescribeUniBackupPolicies~~) operation to query this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s UninstallUniBackupAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s UninstallUniBackupAgentRequest) GoString() string {
	return s.String()
}

func (s *UninstallUniBackupAgentRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *UninstallUniBackupAgentRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UninstallUniBackupAgentRequest) SetPolicyId(v int64) *UninstallUniBackupAgentRequest {
	s.PolicyId = &v
	return s
}

func (s *UninstallUniBackupAgentRequest) SetResourceDirectoryAccountId(v int64) *UninstallUniBackupAgentRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UninstallUniBackupAgentRequest) Validate() error {
	return dara.Validate(s)
}
