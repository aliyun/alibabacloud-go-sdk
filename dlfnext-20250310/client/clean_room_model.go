// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoom interface {
	dara.Model
	String() string
	GoString() string
	SetAllowedRuntimes(v []*string) *CleanRoom
	GetAllowedRuntimes() []*string
	SetCallerAlias(v string) *CleanRoom
	GetCallerAlias() *string
	SetCallerCanExecute(v bool) *CleanRoom
	GetCallerCanExecute() *bool
	SetCallerCanManage(v bool) *CleanRoom
	GetCallerCanManage() *bool
	SetCallerStatus(v string) *CleanRoom
	GetCallerStatus() *string
	SetCleanRoomId(v string) *CleanRoom
	GetCleanRoomId() *string
	SetCleanRoomName(v string) *CleanRoom
	GetCleanRoomName() *string
	SetCollaborators(v []*CleanRoomCollaborator) *CleanRoom
	GetCollaborators() []*CleanRoomCollaborator
	SetComment(v string) *CleanRoom
	GetComment() *string
	SetCreatedAt(v int64) *CleanRoom
	GetCreatedAt() *int64
	SetCreatedBy(v string) *CleanRoom
	GetCreatedBy() *string
	SetOutputDestinations(v []*CleanRoomOutputDestination) *CleanRoom
	GetOutputDestinations() []*CleanRoomOutputDestination
	SetOwner(v string) *CleanRoom
	GetOwner() *string
	SetOwnerTenantId(v int64) *CleanRoom
	GetOwnerTenantId() *int64
	SetStatus(v string) *CleanRoom
	GetStatus() *string
	SetUpdatedAt(v int64) *CleanRoom
	GetUpdatedAt() *int64
	SetUpdatedBy(v string) *CleanRoom
	GetUpdatedBy() *string
}

type CleanRoom struct {
	// 该 Clean Room 允许使用的计算运行时类型列表，创建后不可修改，当前支持 MANAGED_SANDBOX。
	AllowedRuntimes []*string `json:"allowedRuntimes,omitempty" xml:"allowedRuntimes,omitempty" type:"Repeated"`
	// 当前调用方所属账号在该 Clean Room 中的参与方别名。
	//
	// example:
	//
	// partner_a
	CallerAlias *string `json:"callerAlias,omitempty" xml:"callerAlias,omitempty"`
	// 当前调用方是否拥有该 Clean Room 的分析运行权限（EXECUTE_CLEAN_ROOM_TASK），仅 GetCleanRoom 和 UpdateCleanRoom 返回。
	//
	// example:
	//
	// true
	CallerCanExecute *bool `json:"callerCanExecute,omitempty" xml:"callerCanExecute,omitempty"`
	// 当前调用方是否拥有该 Clean Room 的管理权限（主账号或具备租户管理权限的调用方返回 true），仅 GetCleanRoom 和 UpdateCleanRoom 返回。
	//
	// example:
	//
	// true
	CallerCanManage *bool `json:"callerCanManage,omitempty" xml:"callerCanManage,omitempty"`
	// 当前调用方所属账号在该 Clean Room 中的成员状态，取值：INVITED（待接受邀请）、JOINED（已加入）。
	//
	// example:
	//
	// JOINED
	CallerStatus *string `json:"callerStatus,omitempty" xml:"callerStatus,omitempty"`
	// Clean Room 唯一标识，由服务端生成，格式为 cr- 加 UUID。
	//
	// example:
	//
	// cr-123e4567-e89b-12d3-a456-426614174000
	CleanRoomId *string `json:"cleanRoomId,omitempty" xml:"cleanRoomId,omitempty"`
	// Clean Room 名称，在创建者账号内唯一，创建后不可修改。
	//
	// example:
	//
	// partner_analytics_room
	CleanRoomName *string `json:"cleanRoomName,omitempty" xml:"cleanRoomName,omitempty"`
	// Clean Room 内全部参与方信息（含创建者与被邀请方），仅 GetCleanRoom 和 UpdateCleanRoom 返回。
	Collaborators []*CleanRoomCollaborator `json:"collaborators,omitempty" xml:"collaborators,omitempty" type:"Repeated"`
	// Clean Room 备注信息，最长 256 个字符。
	//
	// example:
	//
	// 多方联合营销分析空间
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// Clean Room 创建时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735689600000
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// 创建该 Clean Room 的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	CreatedBy *string `json:"createdBy,omitempty" xml:"createdBy,omitempty"`
	// 由空间创建者配置的分析结果输出目标列表，仅向已加入（JOINED）参与方在 GetCleanRoom 和 UpdateCleanRoom 中返回。
	OutputDestinations []*CleanRoomOutputDestination `json:"outputDestinations,omitempty" xml:"outputDestinations,omitempty" type:"Repeated"`
	// 创建该 Clean Room 的阿里云主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// 创建该 Clean Room 的阿里云主账号 ID。
	//
	// example:
	//
	// 1234567890123456
	OwnerTenantId *int64 `json:"ownerTenantId,omitempty" xml:"ownerTenantId,omitempty"`
	// Clean Room 当前状态，取值：ACTIVE（正常运行）。
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Clean Room 最近一次更新时间，Unix 毫秒时间戳。
	//
	// example:
	//
	// 1735693200000
	UpdatedAt *int64 `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// 最近一次更新该 Clean Room 的调用方主体 ARN。
	//
	// example:
	//
	// acs:ram::1234567890123456:root
	UpdatedBy *string `json:"updatedBy,omitempty" xml:"updatedBy,omitempty"`
}

func (s CleanRoom) String() string {
	return dara.Prettify(s)
}

func (s CleanRoom) GoString() string {
	return s.String()
}

func (s *CleanRoom) GetAllowedRuntimes() []*string {
	return s.AllowedRuntimes
}

func (s *CleanRoom) GetCallerAlias() *string {
	return s.CallerAlias
}

func (s *CleanRoom) GetCallerCanExecute() *bool {
	return s.CallerCanExecute
}

func (s *CleanRoom) GetCallerCanManage() *bool {
	return s.CallerCanManage
}

func (s *CleanRoom) GetCallerStatus() *string {
	return s.CallerStatus
}

func (s *CleanRoom) GetCleanRoomId() *string {
	return s.CleanRoomId
}

func (s *CleanRoom) GetCleanRoomName() *string {
	return s.CleanRoomName
}

func (s *CleanRoom) GetCollaborators() []*CleanRoomCollaborator {
	return s.Collaborators
}

func (s *CleanRoom) GetComment() *string {
	return s.Comment
}

func (s *CleanRoom) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CleanRoom) GetCreatedBy() *string {
	return s.CreatedBy
}

func (s *CleanRoom) GetOutputDestinations() []*CleanRoomOutputDestination {
	return s.OutputDestinations
}

func (s *CleanRoom) GetOwner() *string {
	return s.Owner
}

func (s *CleanRoom) GetOwnerTenantId() *int64 {
	return s.OwnerTenantId
}

func (s *CleanRoom) GetStatus() *string {
	return s.Status
}

func (s *CleanRoom) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *CleanRoom) GetUpdatedBy() *string {
	return s.UpdatedBy
}

func (s *CleanRoom) SetAllowedRuntimes(v []*string) *CleanRoom {
	s.AllowedRuntimes = v
	return s
}

func (s *CleanRoom) SetCallerAlias(v string) *CleanRoom {
	s.CallerAlias = &v
	return s
}

func (s *CleanRoom) SetCallerCanExecute(v bool) *CleanRoom {
	s.CallerCanExecute = &v
	return s
}

func (s *CleanRoom) SetCallerCanManage(v bool) *CleanRoom {
	s.CallerCanManage = &v
	return s
}

func (s *CleanRoom) SetCallerStatus(v string) *CleanRoom {
	s.CallerStatus = &v
	return s
}

func (s *CleanRoom) SetCleanRoomId(v string) *CleanRoom {
	s.CleanRoomId = &v
	return s
}

func (s *CleanRoom) SetCleanRoomName(v string) *CleanRoom {
	s.CleanRoomName = &v
	return s
}

func (s *CleanRoom) SetCollaborators(v []*CleanRoomCollaborator) *CleanRoom {
	s.Collaborators = v
	return s
}

func (s *CleanRoom) SetComment(v string) *CleanRoom {
	s.Comment = &v
	return s
}

func (s *CleanRoom) SetCreatedAt(v int64) *CleanRoom {
	s.CreatedAt = &v
	return s
}

func (s *CleanRoom) SetCreatedBy(v string) *CleanRoom {
	s.CreatedBy = &v
	return s
}

func (s *CleanRoom) SetOutputDestinations(v []*CleanRoomOutputDestination) *CleanRoom {
	s.OutputDestinations = v
	return s
}

func (s *CleanRoom) SetOwner(v string) *CleanRoom {
	s.Owner = &v
	return s
}

func (s *CleanRoom) SetOwnerTenantId(v int64) *CleanRoom {
	s.OwnerTenantId = &v
	return s
}

func (s *CleanRoom) SetStatus(v string) *CleanRoom {
	s.Status = &v
	return s
}

func (s *CleanRoom) SetUpdatedAt(v int64) *CleanRoom {
	s.UpdatedAt = &v
	return s
}

func (s *CleanRoom) SetUpdatedBy(v string) *CleanRoom {
	s.UpdatedBy = &v
	return s
}

func (s *CleanRoom) Validate() error {
	if s.Collaborators != nil {
		for _, item := range s.Collaborators {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.OutputDestinations != nil {
		for _, item := range s.OutputDestinations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
