// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCustomRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeniedPolicyIds(v []*string) *CreateCustomRoleRequest
	GetDeniedPolicyIds() []*string
	SetDescription(v string) *CreateCustomRoleRequest
	GetDescription() *string
	SetPolicyIds(v []*string) *CreateCustomRoleRequest
	GetPolicyIds() []*string
	SetRoleName(v string) *CreateCustomRoleRequest
	GetRoleName() *string
}

type CreateCustomRoleRequest struct {
	// The list of policy IDs denied to the role.
	//
	// example:
	//
	// []
	DeniedPolicyIds []*string `json:"deniedPolicyIds,omitempty" xml:"deniedPolicyIds,omitempty" type:"Repeated"`
	// The description of the role.
	//
	// example:
	//
	// Custom development role
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of policy IDs granted to the role.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["06d81ae2-xxxx-xxxx-xxxx-xxxxxxxxxxxx"]
	PolicyIds []*string `json:"policyIds,omitempty" xml:"policyIds,omitempty" type:"Repeated"`
	// The name of the role.
	//
	// This parameter is required.
	//
	// example:
	//
	// developer-role
	RoleName *string `json:"roleName,omitempty" xml:"roleName,omitempty"`
}

func (s CreateCustomRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCustomRoleRequest) GoString() string {
	return s.String()
}

func (s *CreateCustomRoleRequest) GetDeniedPolicyIds() []*string {
	return s.DeniedPolicyIds
}

func (s *CreateCustomRoleRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateCustomRoleRequest) GetPolicyIds() []*string {
	return s.PolicyIds
}

func (s *CreateCustomRoleRequest) GetRoleName() *string {
	return s.RoleName
}

func (s *CreateCustomRoleRequest) SetDeniedPolicyIds(v []*string) *CreateCustomRoleRequest {
	s.DeniedPolicyIds = v
	return s
}

func (s *CreateCustomRoleRequest) SetDescription(v string) *CreateCustomRoleRequest {
	s.Description = &v
	return s
}

func (s *CreateCustomRoleRequest) SetPolicyIds(v []*string) *CreateCustomRoleRequest {
	s.PolicyIds = v
	return s
}

func (s *CreateCustomRoleRequest) SetRoleName(v string) *CreateCustomRoleRequest {
	s.RoleName = &v
	return s
}

func (s *CreateCustomRoleRequest) Validate() error {
	return dara.Validate(s)
}
