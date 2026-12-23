// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCleanRoomPermission interface {
	dara.Model
	String() string
	GoString() string
	SetPrincipal(v string) *CleanRoomPermission
	GetPrincipal() *string
	SetPrivilege(v string) *CleanRoomPermission
	GetPrivilege() *string
}

type CleanRoomPermission struct {
	// 调用方所属账号内的 RAM 用户或 RAM 角色 ARN，格式为 acs:ram::<accountId>:user/<userName> 或 acs:ram::<accountId>:role/<roleName>。
	//
	// example:
	//
	// acs:ram::1234567890123456:user/analyst
	Principal *string `json:"principal,omitempty" xml:"principal,omitempty"`
	// 授予该主体的空间级权限，取值：BROWSE_CLEAN_ROOM（只读查看空间、资产、分析与运行记录）、EXECUTE_CLEAN_ROOM_TASK（可发起运行并隐含查看权限）、NONE（撤销权限，仅在设置权限时使用）。
	//
	// example:
	//
	// EXECUTE_CLEAN_ROOM_TASK
	Privilege *string `json:"privilege,omitempty" xml:"privilege,omitempty"`
}

func (s CleanRoomPermission) String() string {
	return dara.Prettify(s)
}

func (s CleanRoomPermission) GoString() string {
	return s.String()
}

func (s *CleanRoomPermission) GetPrincipal() *string {
	return s.Principal
}

func (s *CleanRoomPermission) GetPrivilege() *string {
	return s.Privilege
}

func (s *CleanRoomPermission) SetPrincipal(v string) *CleanRoomPermission {
	s.Principal = &v
	return s
}

func (s *CleanRoomPermission) SetPrivilege(v string) *CleanRoomPermission {
	s.Privilege = &v
	return s
}

func (s *CleanRoomPermission) Validate() error {
	return dara.Validate(s)
}
