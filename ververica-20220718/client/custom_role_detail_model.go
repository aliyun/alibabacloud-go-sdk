// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCustomRoleDetail interface {
	dara.Model
	String() string
	GoString() string
	SetCreatedAt(v int64) *CustomRoleDetail
	GetCreatedAt() *int64
	SetDeniedPolicies(v []*CustomRoleDetailDeniedPolicies) *CustomRoleDetail
	GetDeniedPolicies() []*CustomRoleDetailDeniedPolicies
	SetDescription(v string) *CustomRoleDetail
	GetDescription() *string
	SetModifiedAt(v int64) *CustomRoleDetail
	GetModifiedAt() *int64
	SetNamespace(v string) *CustomRoleDetail
	GetNamespace() *string
	SetPolicies(v []*CustomRoleDetailPolicies) *CustomRoleDetail
	GetPolicies() []*CustomRoleDetailPolicies
	SetPreDefined(v bool) *CustomRoleDetail
	GetPreDefined() *bool
	SetRoleId(v string) *CustomRoleDetail
	GetRoleId() *string
	SetRoleName(v string) *CustomRoleDetail
	GetRoleName() *string
	SetWorkspace(v string) *CustomRoleDetail
	GetWorkspace() *string
}

type CustomRoleDetail struct {
	// The creation time. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1714058507
	CreatedAt *int64 `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The directly assigned denied permissions, without expanding sub-policies.
	DeniedPolicies []*CustomRoleDetailDeniedPolicies `json:"deniedPolicies,omitempty" xml:"deniedPolicies,omitempty" type:"Repeated"`
	// The role description.
	//
	// example:
	//
	// Custom development role
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The last modified time. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1714058843
	ModifiedAt *int64 `json:"modifiedAt,omitempty" xml:"modifiedAt,omitempty"`
	// The namespace.
	//
	// example:
	//
	// default-namespace
	Namespace *string `json:"namespace,omitempty" xml:"namespace,omitempty"`
	// The complete set of effective (accepted) permissions, including directly assigned items (source is DIRECT) and items introduced by expanding sub-policies (source is SUB_POLICY).
	Policies []*CustomRoleDetailPolicies `json:"policies,omitempty" xml:"policies,omitempty" type:"Repeated"`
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

func (s CustomRoleDetail) String() string {
	return dara.Prettify(s)
}

func (s CustomRoleDetail) GoString() string {
	return s.String()
}

func (s *CustomRoleDetail) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *CustomRoleDetail) GetDeniedPolicies() []*CustomRoleDetailDeniedPolicies {
	return s.DeniedPolicies
}

func (s *CustomRoleDetail) GetDescription() *string {
	return s.Description
}

func (s *CustomRoleDetail) GetModifiedAt() *int64 {
	return s.ModifiedAt
}

func (s *CustomRoleDetail) GetNamespace() *string {
	return s.Namespace
}

func (s *CustomRoleDetail) GetPolicies() []*CustomRoleDetailPolicies {
	return s.Policies
}

func (s *CustomRoleDetail) GetPreDefined() *bool {
	return s.PreDefined
}

func (s *CustomRoleDetail) GetRoleId() *string {
	return s.RoleId
}

func (s *CustomRoleDetail) GetRoleName() *string {
	return s.RoleName
}

func (s *CustomRoleDetail) GetWorkspace() *string {
	return s.Workspace
}

func (s *CustomRoleDetail) SetCreatedAt(v int64) *CustomRoleDetail {
	s.CreatedAt = &v
	return s
}

func (s *CustomRoleDetail) SetDeniedPolicies(v []*CustomRoleDetailDeniedPolicies) *CustomRoleDetail {
	s.DeniedPolicies = v
	return s
}

func (s *CustomRoleDetail) SetDescription(v string) *CustomRoleDetail {
	s.Description = &v
	return s
}

func (s *CustomRoleDetail) SetModifiedAt(v int64) *CustomRoleDetail {
	s.ModifiedAt = &v
	return s
}

func (s *CustomRoleDetail) SetNamespace(v string) *CustomRoleDetail {
	s.Namespace = &v
	return s
}

func (s *CustomRoleDetail) SetPolicies(v []*CustomRoleDetailPolicies) *CustomRoleDetail {
	s.Policies = v
	return s
}

func (s *CustomRoleDetail) SetPreDefined(v bool) *CustomRoleDetail {
	s.PreDefined = &v
	return s
}

func (s *CustomRoleDetail) SetRoleId(v string) *CustomRoleDetail {
	s.RoleId = &v
	return s
}

func (s *CustomRoleDetail) SetRoleName(v string) *CustomRoleDetail {
	s.RoleName = &v
	return s
}

func (s *CustomRoleDetail) SetWorkspace(v string) *CustomRoleDetail {
	s.Workspace = &v
	return s
}

func (s *CustomRoleDetail) Validate() error {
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

type CustomRoleDetailDeniedPolicies struct {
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

func (s CustomRoleDetailDeniedPolicies) String() string {
	return dara.Prettify(s)
}

func (s CustomRoleDetailDeniedPolicies) GoString() string {
	return s.String()
}

func (s *CustomRoleDetailDeniedPolicies) GetPolicyId() *string {
	return s.PolicyId
}

func (s *CustomRoleDetailDeniedPolicies) GetPolicyName() *string {
	return s.PolicyName
}

func (s *CustomRoleDetailDeniedPolicies) SetPolicyId(v string) *CustomRoleDetailDeniedPolicies {
	s.PolicyId = &v
	return s
}

func (s *CustomRoleDetailDeniedPolicies) SetPolicyName(v string) *CustomRoleDetailDeniedPolicies {
	s.PolicyName = &v
	return s
}

func (s *CustomRoleDetailDeniedPolicies) Validate() error {
	return dara.Validate(s)
}

type CustomRoleDetailPolicies struct {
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
	// The permission source. Valid values:
	//
	// - DIRECT: directly assigned
	//
	// - SUB_POLICY: introduced by recursively expanding sub-policies of directly assigned policies
	//
	// example:
	//
	// DIRECT
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s CustomRoleDetailPolicies) String() string {
	return dara.Prettify(s)
}

func (s CustomRoleDetailPolicies) GoString() string {
	return s.String()
}

func (s *CustomRoleDetailPolicies) GetPolicyId() *string {
	return s.PolicyId
}

func (s *CustomRoleDetailPolicies) GetPolicyName() *string {
	return s.PolicyName
}

func (s *CustomRoleDetailPolicies) GetSource() *string {
	return s.Source
}

func (s *CustomRoleDetailPolicies) SetPolicyId(v string) *CustomRoleDetailPolicies {
	s.PolicyId = &v
	return s
}

func (s *CustomRoleDetailPolicies) SetPolicyName(v string) *CustomRoleDetailPolicies {
	s.PolicyName = &v
	return s
}

func (s *CustomRoleDetailPolicies) SetSource(v string) *CustomRoleDetailPolicies {
	s.Source = &v
	return s
}

func (s *CustomRoleDetailPolicies) Validate() error {
	return dara.Validate(s)
}
