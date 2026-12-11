// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeBackupClientsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIds(v map[string]interface{}) *UpgradeBackupClientsRequest
	GetClientIds() map[string]interface{}
	SetCrossAccountRoleName(v string) *UpgradeBackupClientsRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *UpgradeBackupClientsRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *UpgradeBackupClientsRequest
	GetCrossAccountUserId() *int64
	SetInstanceIds(v map[string]interface{}) *UpgradeBackupClientsRequest
	GetInstanceIds() map[string]interface{}
}

type UpgradeBackupClientsRequest struct {
	// Deprecated
	//
	// The list of backup client IDs. The total number of backup client IDs and ECS instance IDs cannot exceed 100. The actual data type of this parameter is a list of strings. Pass the value as a JSON array, such as ["c-xxx1","c-xxx2"]. If you pass the value as an object, a BadRequest error is returned.
	//
	// example:
	//
	// ["c-*********************"]
	ClientIds map[string]interface{} `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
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
	InstanceIds map[string]interface{} `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
}

func (s UpgradeBackupClientsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeBackupClientsRequest) GoString() string {
	return s.String()
}

func (s *UpgradeBackupClientsRequest) GetClientIds() map[string]interface{} {
	return s.ClientIds
}

func (s *UpgradeBackupClientsRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *UpgradeBackupClientsRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *UpgradeBackupClientsRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *UpgradeBackupClientsRequest) GetInstanceIds() map[string]interface{} {
	return s.InstanceIds
}

func (s *UpgradeBackupClientsRequest) SetClientIds(v map[string]interface{}) *UpgradeBackupClientsRequest {
	s.ClientIds = v
	return s
}

func (s *UpgradeBackupClientsRequest) SetCrossAccountRoleName(v string) *UpgradeBackupClientsRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *UpgradeBackupClientsRequest) SetCrossAccountType(v string) *UpgradeBackupClientsRequest {
	s.CrossAccountType = &v
	return s
}

func (s *UpgradeBackupClientsRequest) SetCrossAccountUserId(v int64) *UpgradeBackupClientsRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *UpgradeBackupClientsRequest) SetInstanceIds(v map[string]interface{}) *UpgradeBackupClientsRequest {
	s.InstanceIds = v
	return s
}

func (s *UpgradeBackupClientsRequest) Validate() error {
	return dara.Validate(s)
}
