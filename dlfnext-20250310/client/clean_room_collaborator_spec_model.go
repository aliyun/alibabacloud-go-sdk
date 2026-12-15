// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomCollaboratorSpec interface {
	dara.Model
	String() string
	GoString() string
	SetAlias(v string) *CleanRoomCollaboratorSpec
	GetAlias() *string
	SetTenantId(v int64) *CleanRoomCollaboratorSpec
	GetTenantId() *int64
}

type CleanRoomCollaboratorSpec struct {
	// The unique alias of the invited participant in the Clean Room. The alias must match the regular expression [a-z][a-z0-9_]{0,63}, cannot be the same as the alias of the creator or other participants, and cannot be modified after creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// partner_b
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// The ID of the Alibaba Cloud account of the invited collaborator. The value must be a positive integer and cannot be the same as the ID of the creator or other invited participants.
	//
	// This parameter is required.
	//
	// example:
	//
	// 9876543210987654
	TenantId *int64 `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CleanRoomCollaboratorSpec) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomCollaboratorSpec) GoString() string {
	return s.String()
}

func (s *CleanRoomCollaboratorSpec) GetAlias() *string {
	return s.Alias
}

func (s *CleanRoomCollaboratorSpec) GetTenantId() *int64 {
	return s.TenantId
}

func (s *CleanRoomCollaboratorSpec) SetAlias(v string) *CleanRoomCollaboratorSpec {
	s.Alias = &v
	return s
}

func (s *CleanRoomCollaboratorSpec) SetTenantId(v int64) *CleanRoomCollaboratorSpec {
	s.TenantId = &v
	return s
}

func (s *CleanRoomCollaboratorSpec) Validate() error {
	return dara.Validate(s)
}
