// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteBackupPolicyMachineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPolicyId(v int64) *DeleteBackupPolicyMachineRequest
	GetPolicyId() *int64
	SetPolicyVersion(v string) *DeleteBackupPolicyMachineRequest
	GetPolicyVersion() *string
	SetResourceDirectoryAccountId(v int64) *DeleteBackupPolicyMachineRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *DeleteBackupPolicyMachineRequest
	GetUuid() *string
	SetUuidList(v []*string) *DeleteBackupPolicyMachineRequest
	GetUuidList() []*string
}

type DeleteBackupPolicyMachineRequest struct {
	// The ID of the anti-ransomware backup policy.
	//
	// > You can call the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 11
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The version of the policy. Valid values:
	//
	// - **1.0.0**
	//
	// - **2.0.0**
	//
	// > You can call the [DescribeBackupPolicies](~~DescribeBackupPolicies~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2.0.0
	PolicyVersion *string `json:"PolicyVersion,omitempty" xml:"PolicyVersion,omitempty"`
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the server protected by the anti-ransomware backup policy.
	//
	// > Either UuidList or UUID must be specified.
	//
	// example:
	//
	// 083036e9-8411-4a9d-83af-9acbd****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
	// The list of UUIDs of the servers protected by the anti-ransomware backup policy.
	//
	// > Either UuidList or UUID must be specified.
	UuidList []*string `json:"UuidList,omitempty" xml:"UuidList,omitempty" type:"Repeated"`
}

func (s DeleteBackupPolicyMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteBackupPolicyMachineRequest) GoString() string {
	return s.String()
}

func (s *DeleteBackupPolicyMachineRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *DeleteBackupPolicyMachineRequest) GetPolicyVersion() *string {
	return s.PolicyVersion
}

func (s *DeleteBackupPolicyMachineRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DeleteBackupPolicyMachineRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DeleteBackupPolicyMachineRequest) GetUuidList() []*string {
	return s.UuidList
}

func (s *DeleteBackupPolicyMachineRequest) SetPolicyId(v int64) *DeleteBackupPolicyMachineRequest {
	s.PolicyId = &v
	return s
}

func (s *DeleteBackupPolicyMachineRequest) SetPolicyVersion(v string) *DeleteBackupPolicyMachineRequest {
	s.PolicyVersion = &v
	return s
}

func (s *DeleteBackupPolicyMachineRequest) SetResourceDirectoryAccountId(v int64) *DeleteBackupPolicyMachineRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DeleteBackupPolicyMachineRequest) SetUuid(v string) *DeleteBackupPolicyMachineRequest {
	s.Uuid = &v
	return s
}

func (s *DeleteBackupPolicyMachineRequest) SetUuidList(v []*string) *DeleteBackupPolicyMachineRequest {
	s.UuidList = v
	return s
}

func (s *DeleteBackupPolicyMachineRequest) Validate() error {
	return dara.Validate(s)
}
