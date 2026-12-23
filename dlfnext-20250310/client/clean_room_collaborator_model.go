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
	// 参与方在 Clean Room 中的唯一别名，同时作为分析 SQL 中引用资产的数据库前缀（<参与方别名>.<资产别名>）。
	//
	// example:
	//
	// partner_a
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// 参与方记录创建时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735689600000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 邀请或添加该参与方的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// 参与方角色，取值：CREATOR（创建者）、COLLABORATOR（协作方）。
	//
	// example:
	//
	// COLLABORATOR
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// 参与方当前加入状态，取值：INVITED（已邀请待加入）、JOINED（已加入）。
	//
	// example:
	//
	// JOINED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// 参与方所属阿里云主账号 ID。
	//
	// example:
	//
	// 1234567890123456
	TenantId *int64 `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// 参与方状态最近一次更新时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735693200000
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 最近一次更新该参与方记录的调用方主体 ARN。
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
