// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRbacPolicy interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *RbacPolicy
	GetDescription() *string
	SetPolicyId(v string) *RbacPolicy
	GetPolicyId() *string
	SetPolicyName(v string) *RbacPolicy
	GetPolicyName() *string
	SetState(v string) *RbacPolicy
	GetState() *string
	SetSubPolicies(v []*string) *RbacPolicy
	GetSubPolicies() []*string
}

type RbacPolicy struct {
	// The policy description.
	//
	// example:
	//
	// Allows viewing the list of custom roles
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The policy ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 06d81ae2-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	PolicyId *string `json:"policyId,omitempty" xml:"policyId,omitempty"`
	// The policy name, which is a globally unique identifier, such as SECURITY__LIST_CUSTOM_ROLES.
	//
	// This parameter is required.
	//
	// example:
	//
	// SECURITY__LIST_CUSTOM_ROLES
	PolicyName *string `json:"policyName,omitempty" xml:"policyName,omitempty"`
	// The policy status. Valid values: ENABLE: Enabled. DISABLE: Disabled.
	//
	// example:
	//
	// ENABLE
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The set of sub-policy names contained in this policy. Having this policy implicitly grants these sub-policies.
	SubPolicies []*string `json:"subPolicies,omitempty" xml:"subPolicies,omitempty" type:"Repeated"`
}

func (s RbacPolicy) String() string {
	return dara.Prettify(s)
}

func (s RbacPolicy) GoString() string {
	return s.String()
}

func (s *RbacPolicy) GetDescription() *string {
	return s.Description
}

func (s *RbacPolicy) GetPolicyId() *string {
	return s.PolicyId
}

func (s *RbacPolicy) GetPolicyName() *string {
	return s.PolicyName
}

func (s *RbacPolicy) GetState() *string {
	return s.State
}

func (s *RbacPolicy) GetSubPolicies() []*string {
	return s.SubPolicies
}

func (s *RbacPolicy) SetDescription(v string) *RbacPolicy {
	s.Description = &v
	return s
}

func (s *RbacPolicy) SetPolicyId(v string) *RbacPolicy {
	s.PolicyId = &v
	return s
}

func (s *RbacPolicy) SetPolicyName(v string) *RbacPolicy {
	s.PolicyName = &v
	return s
}

func (s *RbacPolicy) SetState(v string) *RbacPolicy {
	s.State = &v
	return s
}

func (s *RbacPolicy) SetSubPolicies(v []*string) *RbacPolicy {
	s.SubPolicies = v
	return s
}

func (s *RbacPolicy) Validate() error {
	return dara.Validate(s)
}
