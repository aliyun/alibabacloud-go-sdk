// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCustomRole interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *CustomRole
	GetCreatedAt() *int64
	SetDeniedPolicies(v []*CustomRoleDeniedPolicies) *CustomRole
	GetDeniedPolicies() []*CustomRoleDeniedPolicies
	SetDescription(v string) *CustomRole
	GetDescription() *string
	SetModifiedAt(v int64) *CustomRole
	GetModifiedAt() *int64
	SetNamespace(v string) *CustomRole
	GetNamespace() *string
	SetPolicies(v []*CustomRolePolicies) *CustomRole
	GetPolicies() []*CustomRolePolicies
	SetPreDefined(v bool) *CustomRole
	GetPreDefined() *bool
	SetRoleId(v string) *CustomRole
	GetRoleId() *string
	SetRoleName(v string) *CustomRole
	GetRoleName() *string
	SetWorkspace(v string) *CustomRole
	GetWorkspace() *string
}

type CustomRole struct {
	// The creation time, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1714058507
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The directly assigned denied permissions, excluding expanded sub-policies.
	DeniedPolicies []*CustomRoleDeniedPolicies `json:"deniedPolicies,omitempty" xml:"deniedPolicies,omitempty" type:"Repeated"`
	// The role description.
	//
	// example:
	//
	// Custom development role
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The last modified time, represented as a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1714058843
	ModifiedAt *int64 `json:"modifiedAt,omitempty" xml:"modifiedAt,omitempty"`
	// The project name.
	//
	// example:
	//
	// default-namespace
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The directly assigned accepted permissions, excluding expanded sub-policies.
	Policies []*CustomRolePolicies `json:"policies,omitempty" xml:"policies,omitempty" type:"Repeated"`
	// Specifies whether the role is predefined.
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

func (s CustomRole) String() string {
	return dara.Prettify(s)
}

func (s CustomRole) GoString() string {
	return s.String()
}

func (s *CustomRole) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CustomRole) GetDeniedPolicies() []*CustomRoleDeniedPolicies {
	return s.DeniedPolicies
}

func (s *CustomRole) GetDescription() *string {
	return s.Description
}

func (s *CustomRole) GetModifiedAt() *int64 {
	return s.ModifiedAt
}

func (s *CustomRole) GetNamespace() *string {
	return s.Namespace
}

func (s *CustomRole) GetPolicies() []*CustomRolePolicies {
	return s.Policies
}

func (s *CustomRole) GetPreDefined() *bool {
	return s.PreDefined
}

func (s *CustomRole) GetRoleId() *string {
	return s.RoleId
}

func (s *CustomRole) GetRoleName() *string {
	return s.RoleName
}

func (s *CustomRole) GetWorkspace() *string {
	return s.Workspace
}

func (s *CustomRole) SetCreatedAt(v int64) *CustomRole {
	s.CreatedAt = &v
	return s
}

func (s *CustomRole) SetDeniedPolicies(v []*CustomRoleDeniedPolicies) *CustomRole {
	s.DeniedPolicies = v
	return s
}

func (s *CustomRole) SetDescription(v string) *CustomRole {
	s.Description = &v
	return s
}

func (s *CustomRole) SetModifiedAt(v int64) *CustomRole {
	s.ModifiedAt = &v
	return s
}

func (s *CustomRole) SetNamespace(v string) *CustomRole {
	s.Namespace = &v
	return s
}

func (s *CustomRole) SetPolicies(v []*CustomRolePolicies) *CustomRole {
	s.Policies = v
	return s
}

func (s *CustomRole) SetPreDefined(v bool) *CustomRole {
	s.PreDefined = &v
	return s
}

func (s *CustomRole) SetRoleId(v string) *CustomRole {
	s.RoleId = &v
	return s
}

func (s *CustomRole) SetRoleName(v string) *CustomRole {
	s.RoleName = &v
	return s
}

func (s *CustomRole) SetWorkspace(v string) *CustomRole {
	s.Workspace = &v
	return s
}

func (s *CustomRole) Validate() error {
	if s.DeniedPolicies != nil {
		for _, item := range s.DeniedPolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Policies != nil {
		for _, item := range s.Policies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CustomRoleDeniedPolicies struct {
	// The policy ID.
	//
	// example:
	//
	// 06d81ae2-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	PolicyId *string `json:"policyId,omitempty" xml:"policyId,omitempty"`
	// The policy name.
	//
	// example:
	//
	// SECURITY__LIST_CUSTOM_ROLES
	PolicyName *string `json:"policyName,omitempty" xml:"policyName,omitempty"`
}

func (s CustomRoleDeniedPolicies) String() string {
	return dara.Prettify(s)
}

func (s CustomRoleDeniedPolicies) GoString() string {
	return s.String()
}

func (s *CustomRoleDeniedPolicies) GetPolicyId() *string {
	return s.PolicyId
}

func (s *CustomRoleDeniedPolicies) GetPolicyName() *string {
	return s.PolicyName
}

func (s *CustomRoleDeniedPolicies) SetPolicyId(v string) *CustomRoleDeniedPolicies {
	s.PolicyId = &v
	return s
}

func (s *CustomRoleDeniedPolicies) SetPolicyName(v string) *CustomRoleDeniedPolicies {
	s.PolicyName = &v
	return s
}

func (s *CustomRoleDeniedPolicies) Validate() error {
	return dara.Validate(s)
}

type CustomRolePolicies struct {
	// The policy ID.
	//
	// example:
	//
	// 06d81ae2-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	PolicyId *string `json:"policyId,omitempty" xml:"policyId,omitempty"`
	// The policy name.
	//
	// example:
	//
	// SECURITY__LIST_CUSTOM_ROLES
	PolicyName *string `json:"policyName,omitempty" xml:"policyName,omitempty"`
}

func (s CustomRolePolicies) String() string {
	return dara.Prettify(s)
}

func (s CustomRolePolicies) GoString() string {
	return s.String()
}

func (s *CustomRolePolicies) GetPolicyId() *string {
	return s.PolicyId
}

func (s *CustomRolePolicies) GetPolicyName() *string {
	return s.PolicyName
}

func (s *CustomRolePolicies) SetPolicyId(v string) *CustomRolePolicies {
	s.PolicyId = &v
	return s
}

func (s *CustomRolePolicies) SetPolicyName(v string) *CustomRolePolicies {
	s.PolicyName = &v
	return s
}

func (s *CustomRolePolicies) Validate() error {
	return dara.Validate(s)
}
