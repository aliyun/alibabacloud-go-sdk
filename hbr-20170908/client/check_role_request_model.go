// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckRoleType(v string) *CheckRoleRequest
	GetCheckRoleType() *string
	SetCrossAccountRoleName(v string) *CheckRoleRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountUserId(v int64) *CheckRoleRequest
	GetCrossAccountUserId() *int64
}

type CheckRoleRequest struct {
	// The role type. Valid values:
	//
	// - EcsRole: ECS resource access permissions.
	//
	// - CsgRole: Cloud Storage Gateway backup permissions.
	//
	// - NasRole: NAS backup permissions.
	//
	// - OssRole: OSS backup permissions.
	//
	// - UdmRole: ECS instance backup permissions.
	//
	// - VMwareLocalRole: on-premises VMware virtual machine backup permissions.
	//
	// - VMwareCloudRole: cloud VMware virtual machine backup permissions.
	//
	// - EcsBackupRole: ECS backup permissions.
	//
	// - OtsRole: OTS backup permissions.
	//
	// - CrossAccountRole: cross-account backup permissions.
	//
	// example:
	//
	// OssRole
	CheckRoleType *string `json:"CheckRoleType,omitempty" xml:"CheckRoleType,omitempty"`
	// The name of the role created in the RAM of the source account for cross-account backups managed by the current account.
	//
	// example:
	//
	// BackupRole
	CrossAccountRoleName *string `json:"CrossAccountRoleName,omitempty" xml:"CrossAccountRoleName,omitempty"`
	// The ID of the source account for cross-account backups managed by the current account.
	//
	// example:
	//
	// 158975xxxxx4625
	CrossAccountUserId *int64 `json:"CrossAccountUserId,omitempty" xml:"CrossAccountUserId,omitempty"`
}

func (s CheckRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckRoleRequest) GoString() string {
	return s.String()
}

func (s *CheckRoleRequest) GetCheckRoleType() *string {
	return s.CheckRoleType
}

func (s *CheckRoleRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *CheckRoleRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *CheckRoleRequest) SetCheckRoleType(v string) *CheckRoleRequest {
	s.CheckRoleType = &v
	return s
}

func (s *CheckRoleRequest) SetCrossAccountRoleName(v string) *CheckRoleRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *CheckRoleRequest) SetCrossAccountUserId(v int64) *CheckRoleRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *CheckRoleRequest) Validate() error {
	return dara.Validate(s)
}
