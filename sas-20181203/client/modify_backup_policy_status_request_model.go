// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyBackupPolicyStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *ModifyBackupPolicyStatusRequest
	GetId() *int64
	SetPolicyVersion(v string) *ModifyBackupPolicyStatusRequest
	GetPolicyVersion() *string
	SetResourceDirectoryAccountId(v int64) *ModifyBackupPolicyStatusRequest
	GetResourceDirectoryAccountId() *int64
	SetStatus(v string) *ModifyBackupPolicyStatusRequest
	GetStatus() *string
}

type ModifyBackupPolicyStatusRequest struct {
	// The ID of the protection policy to start or shutdown.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30490
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// Deprecated
	//
	// The version of the policy to enable or disable. Set the value to **2.0.0**, which indicates that the version of the policy to enable or disable is 2.0.0.
	//
	// example:
	//
	// 2.0.0
	PolicyVersion *string `json:"PolicyVersion,omitempty" xml:"PolicyVersion,omitempty"`
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies whether to enable or disable the protection policy. Valid values:
	//
	// - **enabled**: enables the protection policy. After the policy is enabled, the anti-ransomware feature protects your server data by backing up data on specified servers based on the protection policy.
	//
	// - **disabled**: disables the protection policy. After the policy is disabled, running backup nodes are stopped.
	//
	// > Backup nodes consume network bandwidth when you execute them. We recommend that you enable the policy and execute data backup nodes during off-peak hours.
	//
	// This parameter is required.
	//
	// example:
	//
	// enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ModifyBackupPolicyStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyBackupPolicyStatusRequest) GoString() string {
	return s.String()
}

func (s *ModifyBackupPolicyStatusRequest) GetId() *int64 {
	return s.Id
}

func (s *ModifyBackupPolicyStatusRequest) GetPolicyVersion() *string {
	return s.PolicyVersion
}

func (s *ModifyBackupPolicyStatusRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ModifyBackupPolicyStatusRequest) GetStatus() *string {
	return s.Status
}

func (s *ModifyBackupPolicyStatusRequest) SetId(v int64) *ModifyBackupPolicyStatusRequest {
	s.Id = &v
	return s
}

func (s *ModifyBackupPolicyStatusRequest) SetPolicyVersion(v string) *ModifyBackupPolicyStatusRequest {
	s.PolicyVersion = &v
	return s
}

func (s *ModifyBackupPolicyStatusRequest) SetResourceDirectoryAccountId(v int64) *ModifyBackupPolicyStatusRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ModifyBackupPolicyStatusRequest) SetStatus(v string) *ModifyBackupPolicyStatusRequest {
	s.Status = &v
	return s
}

func (s *ModifyBackupPolicyStatusRequest) Validate() error {
	return dara.Validate(s)
}
