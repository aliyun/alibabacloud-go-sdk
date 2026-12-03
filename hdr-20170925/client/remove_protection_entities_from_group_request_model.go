// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveProtectionEntitiesFromGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeletionProtection(v bool) *RemoveProtectionEntitiesFromGroupRequest
	GetDeletionProtection() *bool
	SetEntityIds(v string) *RemoveProtectionEntitiesFromGroupRequest
	GetEntityIds() *string
	SetGroupId(v string) *RemoveProtectionEntitiesFromGroupRequest
	GetGroupId() *string
}

type RemoveProtectionEntitiesFromGroupRequest struct {
	// Specifies whether to enable deletion protection. Valid values: true and false.
	DeletionProtection *bool `json:"DeletionProtection,omitempty" xml:"DeletionProtection,omitempty"`
	// The protected instance IDs. Separate multiple IDs with commas. You can specify a maximum of 10 IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// pi-0000000000001
	EntityIds *string `json:"EntityIds,omitempty" xml:"EntityIds,omitempty"`
	// The ID of the protection group.
	//
	// This parameter is required.
	//
	// example:
	//
	// pg-0000000000001
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
}

func (s RemoveProtectionEntitiesFromGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveProtectionEntitiesFromGroupRequest) GoString() string {
	return s.String()
}

func (s *RemoveProtectionEntitiesFromGroupRequest) GetDeletionProtection() *bool {
	return s.DeletionProtection
}

func (s *RemoveProtectionEntitiesFromGroupRequest) GetEntityIds() *string {
	return s.EntityIds
}

func (s *RemoveProtectionEntitiesFromGroupRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *RemoveProtectionEntitiesFromGroupRequest) SetDeletionProtection(v bool) *RemoveProtectionEntitiesFromGroupRequest {
	s.DeletionProtection = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupRequest) SetEntityIds(v string) *RemoveProtectionEntitiesFromGroupRequest {
	s.EntityIds = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupRequest) SetGroupId(v string) *RemoveProtectionEntitiesFromGroupRequest {
	s.GroupId = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupRequest) Validate() error {
	return dara.Validate(s)
}
