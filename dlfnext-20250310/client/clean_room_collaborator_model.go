// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomCollaborator interface {
	dara.Model
	String() string
	GoString() string
	SetAlias(v string) *CleanRoomCollaborator
	GetAlias() *string
	SetCreatedAt(v int64) *CleanRoomCollaborator
	GetCreatedAt() *int64
	SetCreatedBy(v string) *CleanRoomCollaborator
	GetCreatedBy() *string
	SetRole(v string) *CleanRoomCollaborator
	GetRole() *string
	SetStatus(v string) *CleanRoomCollaborator
	GetStatus() *string
	SetTenantId(v int64) *CleanRoomCollaborator
	GetTenantId() *int64
	SetUpdatedAt(v int64) *CleanRoomCollaborator
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *CleanRoomCollaborator
	GetUpdatedBy() *string
}

type CleanRoomCollaborator struct {
	// The unique alias of the participant in the Clean Room, which also serves as the database prefix for referencing assets in analytical SQL statements (<participant alias>.<asset alias>).
	//
	// example:
	//
	// partner_a
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// The time when the participant record was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735689600000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The ARN of the caller principal that invited or added the participant.
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// The role of the participant. Valid values:
	//
	// - CREATOR: The creator.
	//
	// - COLLABORATOR: The collaborator.
	//
	// example:
	//
	// COLLABORATOR
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The current join status of the participant. Valid values:
	//
	// - INVITED: The participant is invited and pending to join.
	//
	// - JOINED: The participant has joined.
	//
	// example:
	//
	// JOINED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the Alibaba Cloud account to which the participant belongs.
	//
	// example:
	//
	// 1234567890123456
	TenantId *int64 `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The time when the participant status was last updated. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735693200000
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The ARN of the caller principal that last updated the participant record.
	//
	// example:
	//
	// acs:ram::9876543210987654:root
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
}

func (s CleanRoomCollaborator) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomCollaborator) GoString() string {
	return s.String()
}

func (s *CleanRoomCollaborator) GetAlias() *string {
	return s.Alias
}

func (s *CleanRoomCollaborator) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CleanRoomCollaborator) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *CleanRoomCollaborator) GetRole() *string {
	return s.Role
}

func (s *CleanRoomCollaborator) GetStatus() *string {
	return s.Status
}

func (s *CleanRoomCollaborator) GetTenantId() *int64 {
	return s.TenantId
}

func (s *CleanRoomCollaborator) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *CleanRoomCollaborator) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *CleanRoomCollaborator) SetAlias(v string) *CleanRoomCollaborator {
	s.Alias = &v
	return s
}

func (s *CleanRoomCollaborator) SetCreatedAt(v int64) *CleanRoomCollaborator {
	s.CreatedAt = &v
	return s
}

func (s *CleanRoomCollaborator) SetCreatedBy(v string) *CleanRoomCollaborator {
	s.CreatedBy = &v
	return s
}

func (s *CleanRoomCollaborator) SetRole(v string) *CleanRoomCollaborator {
	s.Role = &v
	return s
}

func (s *CleanRoomCollaborator) SetStatus(v string) *CleanRoomCollaborator {
	s.Status = &v
	return s
}

func (s *CleanRoomCollaborator) SetTenantId(v int64) *CleanRoomCollaborator {
	s.TenantId = &v
	return s
}

func (s *CleanRoomCollaborator) SetUpdatedAt(v int64) *CleanRoomCollaborator {
	s.UpdatedAt = &v
	return s
}

func (s *CleanRoomCollaborator) SetUpdatedBy(v string) *CleanRoomCollaborator {
	s.UpdatedBy = &v
	return s
}

func (s *CleanRoomCollaborator) Validate() error {
	return dara.Validate(s)
}
