// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUninstallBackupClientsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientIds(v map[string]interface{}) *UninstallBackupClientsRequest
	GetClientIds() map[string]interface{}
	SetCrossAccountRoleName(v string) *UninstallBackupClientsRequest
	GetCrossAccountRoleName() *string
	SetCrossAccountType(v string) *UninstallBackupClientsRequest
	GetCrossAccountType() *string
	SetCrossAccountUserId(v int64) *UninstallBackupClientsRequest
	GetCrossAccountUserId() *int64
	SetInstanceIds(v map[string]interface{}) *UninstallBackupClientsRequest
	GetInstanceIds() map[string]interface{}
}

type UninstallBackupClientsRequest struct {
	// The IDs of the backup clients. The total number of client IDs and ECS instance IDs cannot exceed 20. Otherwise, an error is reported.
	//
	// example:
	//
	// ["c-*********************"]
	ClientIds map[string]interface{} `json:"ClientIds,omitempty" xml:"ClientIds,omitempty"`
	// The name of the role created in Resource Access Management (RAM) of the source account for cross-account backup.
	//
	// example:
	//
	// BackupRole
	CrossAccountRoleName *string `json:"CrossAccountRoleName,omitempty" xml:"CrossAccountRoleName,omitempty"`
	// The cross-account backup type. Valid values:
	//
	// - SELF_ACCOUNT: backup within the current account
	//
	// - CROSS_ACCOUNT: cross-account backup
	//
	// example:
	//
	// CROSS_ACCOUNT
	CrossAccountType *string `json:"CrossAccountType,omitempty" xml:"CrossAccountType,omitempty"`
	// The ID of the source account used for the cross-account backup feature.
	//
	// example:
	//
	// 129349237xxxxx
	CrossAccountUserId *int64 `json:"CrossAccountUserId,omitempty" xml:"CrossAccountUserId,omitempty"`
	// The ECS instance IDs. You can specify up to 20 instance IDs.
	//
	// example:
	//
	// ["i-0xi5wj5*****v3j3bh2gj5"]
	InstanceIds map[string]interface{} `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
}

func (s UninstallBackupClientsRequest) String() string {
	return dara.Prettify(s)
}

func (s UninstallBackupClientsRequest) GoString() string {
	return s.String()
}

func (s *UninstallBackupClientsRequest) GetClientIds() map[string]interface{} {
	return s.ClientIds
}

func (s *UninstallBackupClientsRequest) GetCrossAccountRoleName() *string {
	return s.CrossAccountRoleName
}

func (s *UninstallBackupClientsRequest) GetCrossAccountType() *string {
	return s.CrossAccountType
}

func (s *UninstallBackupClientsRequest) GetCrossAccountUserId() *int64 {
	return s.CrossAccountUserId
}

func (s *UninstallBackupClientsRequest) GetInstanceIds() map[string]interface{} {
	return s.InstanceIds
}

func (s *UninstallBackupClientsRequest) SetClientIds(v map[string]interface{}) *UninstallBackupClientsRequest {
	s.ClientIds = v
	return s
}

func (s *UninstallBackupClientsRequest) SetCrossAccountRoleName(v string) *UninstallBackupClientsRequest {
	s.CrossAccountRoleName = &v
	return s
}

func (s *UninstallBackupClientsRequest) SetCrossAccountType(v string) *UninstallBackupClientsRequest {
	s.CrossAccountType = &v
	return s
}

func (s *UninstallBackupClientsRequest) SetCrossAccountUserId(v int64) *UninstallBackupClientsRequest {
	s.CrossAccountUserId = &v
	return s
}

func (s *UninstallBackupClientsRequest) SetInstanceIds(v map[string]interface{}) *UninstallBackupClientsRequest {
	s.InstanceIds = v
	return s
}

func (s *UninstallBackupClientsRequest) Validate() error {
	return dara.Validate(s)
}
