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
	// 被邀请方在 Clean Room 中的唯一别名，匹配 [a-z][a-z0-9_]{0,63}，不能与创建者或其他参与方重复，创建后不可修改。
	//
	// This parameter is required.
	//
	// example:
	//
	// partner_b
	Alias *string `json:"alias,omitempty" xml:"alias,omitempty"`
	// 被邀请协作方的阿里云主账号 ID，须为正整数，不能与创建者或其他被邀请方重复。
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
