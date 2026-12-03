// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCustomRoleBrief interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *CustomRoleBrief
	GetCreatedAt() *int64
	SetDescription(v string) *CustomRoleBrief
	GetDescription() *string
	SetModifiedAt(v int64) *CustomRoleBrief
	GetModifiedAt() *int64
	SetNamespace(v string) *CustomRoleBrief
	GetNamespace() *string
	SetPreDefined(v bool) *CustomRoleBrief
	GetPreDefined() *bool
	SetRoleId(v string) *CustomRoleBrief
	GetRoleId() *string
	SetRoleName(v string) *CustomRoleBrief
	GetRoleName() *string
	SetWorkspace(v string) *CustomRoleBrief
	GetWorkspace() *string
}

type CustomRoleBrief struct {
	// The creation time. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1714058507
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The role description.
	//
	// example:
	//
	// Custom development role
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The last modification time. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1714058843
	ModifiedAt *int64 `json:"modifiedAt,omitempty" xml:"modifiedAt,omitempty"`
	// The project namespace name.
	//
	// example:
	//
	// default-namespace
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// Indicates whether the role is predefined.
	PreDefined *bool `json:"preDefined,omitempty" xml:"preDefined,omitempty"`
	// The role ID.
	//
	// example:
	//
	// 5f2d9a8c-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	RoleId *string `json:"roleId,omitempty" xml:"roleId,omitempty"`
	// The role name.
	//
	// This parameter is required.
	//
	// example:
	//
	// developer-role
	RoleName *string `json:"roleName,omitempty" xml:"roleName,omitempty"`
	// The workspace ID.
	//
	// example:
	//
	// a14bd5d90a****
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CustomRoleBrief) String() string {
	return dara.Prettify(s)
}

func (s CustomRoleBrief) GoString() string {
	return s.String()
}

func (s *CustomRoleBrief) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CustomRoleBrief) GetDescription() *string {
	return s.Description
}

func (s *CustomRoleBrief) GetModifiedAt() *int64 {
	return s.ModifiedAt
}

func (s *CustomRoleBrief) GetNamespace() *string {
	return s.Namespace
}

func (s *CustomRoleBrief) GetPreDefined() *bool {
	return s.PreDefined
}

func (s *CustomRoleBrief) GetRoleId() *string {
	return s.RoleId
}

func (s *CustomRoleBrief) GetRoleName() *string {
	return s.RoleName
}

func (s *CustomRoleBrief) GetWorkspace() *string {
	return s.Workspace
}

func (s *CustomRoleBrief) SetCreatedAt(v int64) *CustomRoleBrief {
	s.CreatedAt = &v
	return s
}

func (s *CustomRoleBrief) SetDescription(v string) *CustomRoleBrief {
	s.Description = &v
	return s
}

func (s *CustomRoleBrief) SetModifiedAt(v int64) *CustomRoleBrief {
	s.ModifiedAt = &v
	return s
}

func (s *CustomRoleBrief) SetNamespace(v string) *CustomRoleBrief {
	s.Namespace = &v
	return s
}

func (s *CustomRoleBrief) SetPreDefined(v bool) *CustomRoleBrief {
	s.PreDefined = &v
	return s
}

func (s *CustomRoleBrief) SetRoleId(v string) *CustomRoleBrief {
	s.RoleId = &v
	return s
}

func (s *CustomRoleBrief) SetRoleName(v string) *CustomRoleBrief {
	s.RoleName = &v
	return s
}

func (s *CustomRoleBrief) SetWorkspace(v string) *CustomRoleBrief {
	s.Workspace = &v
	return s
}

func (s *CustomRoleBrief) Validate() error {
	return dara.Validate(s)
}
