// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCustomRoleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeniedPolicyIds(v []*string) *UpdateCustomRoleRequest
	GetDeniedPolicyIds() []*string
	SetDescription(v string) *UpdateCustomRoleRequest
	GetDescription() *string
	SetPolicyIds(v []*string) *UpdateCustomRoleRequest
	GetPolicyIds() []*string
}

type UpdateCustomRoleRequest struct {
	// The list of policy IDs denied to the role.
	//
	// example:
	//
	// []
	DeniedPolicyIds []*string `json:"deniedPolicyIds,omitempty" xml:"deniedPolicyIds,omitempty" type:"Repeated"`
	// The role description.
	//
	// example:
	//
	// Custom development role
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of policy IDs granted to the role.
	//
	// example:
	//
	// ["06d81ae2-xxxx-xxxx-xxxx-xxxxxxxxxxxx"]
	PolicyIds []*string `json:"policyIds,omitempty" xml:"policyIds,omitempty" type:"Repeated"`
}

func (s UpdateCustomRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCustomRoleRequest) GoString() string {
	return s.String()
}

func (s *UpdateCustomRoleRequest) GetDeniedPolicyIds() []*string {
	return s.DeniedPolicyIds
}

func (s *UpdateCustomRoleRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateCustomRoleRequest) GetPolicyIds() []*string {
	return s.PolicyIds
}

func (s *UpdateCustomRoleRequest) SetDeniedPolicyIds(v []*string) *UpdateCustomRoleRequest {
	s.DeniedPolicyIds = v
	return s
}

func (s *UpdateCustomRoleRequest) SetDescription(v string) *UpdateCustomRoleRequest {
	s.Description = &v
	return s
}

func (s *UpdateCustomRoleRequest) SetPolicyIds(v []*string) *UpdateCustomRoleRequest {
	s.PolicyIds = v
	return s
}

func (s *UpdateCustomRoleRequest) Validate() error {
	return dara.Validate(s)
}
