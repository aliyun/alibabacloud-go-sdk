// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeBackupClientsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIdsShrink(v string) *UpgradeBackupClientsShrinkRequest
	GetClientIdsShrink() *string
	SetCrossAccountRoleName(v string) *UpgradeBackupClientsShrinkRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *UpgradeBackupClientsShrinkRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *UpgradeBackupClientsShrinkRequest
	GetCrossAccountUserId() *int64
	SetInstanceIdsShrink(v string) *UpgradeBackupClientsShrinkRequest
	GetInstanceIdsShrink() *string
}

type UpgradeBackupClientsShrinkRequest struct {
	// Deprecated
	//
	// The list of backup client IDs. The total number of backup client IDs and ECS instance IDs cannot exceed 100. The actual data type of this parameter is a list of strings. Pass the value as a JSON array, such as ["c-xxx1","c-xxx2"]. If you pass the value as an object, a BadRequest error is returned.
	//
	// example:
	//
	// ["c-*********************"]
	ClientIdsShrink *string `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
	// The name of the RAM role created in the source account for cross-account backup.
	//
	// example:
	//
	// hbrcrossrole
	CrossAccountRoleName *string `json:"CrossAccountRoleName,omitempty" xml:"CrossAccountRoleName,omitempty"`
	// The cross-account backup type. Valid values:
	//
	// - SELF_ACCOUNT: Backs up data within the current account.
	//
	// - CROSS_ACCOUNT: Backs up data across accounts.
	//
	// example:
	//
	// CROSS_ACCOUNT
	CrossAccountType *string `json:"CrossAccountType,omitempty" xml:"CrossAccountType,omitempty"`
	// The ID of the source account used for cross-account backup.
	//
	// example:
	//
	// 1283948272xxxxx
	CrossAccountUserId *int64 `json:"CrossAccountUserId,omitempty" xml:"CrossAccountUserId,omitempty"`
	// Deprecated
	//
	// The list of ECS instance IDs. The total number of ECS instance IDs and backup client IDs cannot exceed 100. The actual data type of this parameter is a list of strings. Pass the value as a JSON array, such as ["i-xxx1","i-xxx2"]. If you pass the value as an object, a BadRequest error is returned.
	//
	// example:
	//
	// ["i-0xi5wj******3j3bh2gj5"]
	InstanceIdsShrink *string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
}

func (s UpgradeBackupClientsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeBackupClientsShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpgradeBackupClientsShrinkRequest) GetClientIdsShrink() *string {
	return s.ClientIdsShrink
}

func (s *UpgradeBackupClientsShrinkRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *UpgradeBackupClientsShrinkRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *UpgradeBackupClientsShrinkRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *UpgradeBackupClientsShrinkRequest) GetInstanceIdsShrink() *string {
	return s.InstanceIdsShrink
}

func (s *UpgradeBackupClientsShrinkRequest) SetClientIdsShrink(v string) *UpgradeBackupClientsShrinkRequest {
	s.ClientIdsShrink = &v
	return s
}

func (s *UpgradeBackupClientsShrinkRequest) SetCrossAccountRoleName(v string) *UpgradeBackupClientsShrinkRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *UpgradeBackupClientsShrinkRequest) SetCrossAccountType(v string) *UpgradeBackupClientsShrinkRequest {
	s.CrossAccountType = &v
	return s
}

func (s *UpgradeBackupClientsShrinkRequest) SetCrossAccountUserId(v int64) *UpgradeBackupClientsShrinkRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *UpgradeBackupClientsShrinkRequest) SetInstanceIdsShrink(v string) *UpgradeBackupClientsShrinkRequest {
	s.InstanceIdsShrink = &v
	return s
}

func (s *UpgradeBackupClientsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
