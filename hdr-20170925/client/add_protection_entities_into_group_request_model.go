// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProtectionEntitiesIntoGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentPort(v int32) *AddProtectionEntitiesIntoGroupRequest
	GetAgentPort() *int32
	SetDeletionProtection(v bool) *AddProtectionEntitiesIntoGroupRequest
	GetDeletionProtection() *bool
	SetGroupId(v string) *AddProtectionEntitiesIntoGroupRequest
	GetGroupId() *string
	SetInstanceIds(v string) *AddProtectionEntitiesIntoGroupRequest
	GetInstanceIds() *string
	SetStorageSetId(v string) *AddProtectionEntitiesIntoGroupRequest
	GetStorageSetId() *string
	SetStorageSetPartitionNumber(v int32) *AddProtectionEntitiesIntoGroupRequest
	GetStorageSetPartitionNumber() *int32
}

type AddProtectionEntitiesIntoGroupRequest struct {
	// The agent port.
	//
	// example:
	//
	// 9080
	AgentPort *int32 `json:"AgentPort,omitempty" xml:"AgentPort,omitempty"`
	// Specifies whether to enable deletion protection. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The ID of the protection group.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-0000000000001
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The ECS instance IDs. Separate multiple IDs with commas. You can specify up to 10 IDs.
	//
	// example:
	//
	// i-0000000000001
	InstanceIds *string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
	// The ID of the storage set. Specify the storage set to be used by drill cloud disks.
	//
	// example:
	//
	// ss-0000000000001
	StorageSetId *string `json:"StorageSetId,omitempty" xml:"StorageSetId,omitempty"`
	// The partition number of the storage set.
	//
	// example:
	//
	// 1
	StorageSetPartitionNumber *int32 `json:"StorageSetPartitionNumber,omitempty" xml:"StorageSetPartitionNumber,omitempty"`
}

func (s AddProtectionEntitiesIntoGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s AddProtectionEntitiesIntoGroupRequest) GoString() string {
	return s.String()
}

func (s *AddProtectionEntitiesIntoGroupRequest) GetAgentPort() *int32 {
	return s.AgentPort
}

func (s *AddProtectionEntitiesIntoGroupRequest) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *AddProtectionEntitiesIntoGroupRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *AddProtectionEntitiesIntoGroupRequest) GetInstanceIds() *string {
	return s.InstanceIds
}

func (s *AddProtectionEntitiesIntoGroupRequest) GetStorageSetId() *string {
	return s.StorageSetId
}

func (s *AddProtectionEntitiesIntoGroupRequest) GetStorageSetPartitionNumber() *int32 {
	return s.StorageSetPartitionNumber
}

func (s *AddProtectionEntitiesIntoGroupRequest) SetAgentPort(v int32) *AddProtectionEntitiesIntoGroupRequest {
	s.AgentPort = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupRequest) SetDeletionProtection(v bool) *AddProtectionEntitiesIntoGroupRequest {
	s.DeletionProtection = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupRequest) SetGroupId(v string) *AddProtectionEntitiesIntoGroupRequest {
	s.GroupId = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupRequest) SetInstanceIds(v string) *AddProtectionEntitiesIntoGroupRequest {
	s.InstanceIds = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupRequest) SetStorageSetId(v string) *AddProtectionEntitiesIntoGroupRequest {
	s.StorageSetId = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupRequest) SetStorageSetPartitionNumber(v int32) *AddProtectionEntitiesIntoGroupRequest {
	s.StorageSetPartitionNumber = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupRequest) Validate() error {
	return dara.Validate(s)
}
