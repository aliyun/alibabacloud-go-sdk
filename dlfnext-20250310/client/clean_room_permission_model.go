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
	// The ARN of the RAM user or RAM role in the caller\"s account. The format is acs:ram::<accountId>:user/<userName> or acs:ram::<accountId>:role/<roleName>.
	//
	// example:
	//
	// acs:ram::1234567890123456:user/analyst
	Principal *string `json:"principal,omitempty" xml:"principal,omitempty"`
	// The workspace-level permissions granted to the principal. Valid values:
	//
	// - BROWSE_CLEAN_ROOM: Grants read-only access to view the workspace, assets, analysis, and execution records.
	//
	// - EXECUTE_CLEAN_ROOM_TASK: Grants permission to initiate executions, which implicitly includes view permissions.
	//
	// - NONE: Revokes permissions. This value is used only when setting permissions.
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
