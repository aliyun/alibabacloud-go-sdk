// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInstallUniBackupAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPolicyId(v int64) *InstallUniBackupAgentRequest
	GetPolicyId() *int64
	SetResourceDirectoryAccountId(v int64) *InstallUniBackupAgentRequest
	GetResourceDirectoryAccountId() *int64
}

type InstallUniBackupAgentRequest struct {
	// The ID of the database anti-ransomware backup policy.
	//
	// > You can call the [DescribeUniBackupPolicies](~~DescribeUniBackupPolicies~~) operation to query the value of this parameter.
	//
	// Before the call, use DescribeUniBackupPolicies to verify that AgentStatus is not INSTALLING. If it is INSTALLING, wait for the current installation to complete before calling this operation.
	//
	// Before obtaining a valid PolicyId, you must first install the Security Center agent on the ECS instance, complete database discovery or manual registration, and then create a backup policy by calling CreateUniBackupPolicy.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s InstallUniBackupAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s InstallUniBackupAgentRequest) GoString() string {
	return s.String()
}

func (s *InstallUniBackupAgentRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *InstallUniBackupAgentRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *InstallUniBackupAgentRequest) SetPolicyId(v int64) *InstallUniBackupAgentRequest {
	s.PolicyId = &v
	return s
}

func (s *InstallUniBackupAgentRequest) SetResourceDirectoryAccountId(v int64) *InstallUniBackupAgentRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *InstallUniBackupAgentRequest) Validate() error {
	return dara.Validate(s)
}
