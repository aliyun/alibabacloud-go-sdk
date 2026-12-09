// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCheckPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDependentPolicyId(v int64) *UpdateCheckPolicyRequest
	GetDependentPolicyId() *int64
	SetPolicyId(v int64) *UpdateCheckPolicyRequest
	GetPolicyId() *int64
	SetPolicyShowName(v string) *UpdateCheckPolicyRequest
	GetPolicyShowName() *string
	SetPolicyType(v string) *UpdateCheckPolicyRequest
	GetPolicyType() *string
	SetResourceDirectoryAccountId(v int64) *UpdateCheckPolicyRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *UpdateCheckPolicyRequest
	GetType() *string
}

type UpdateCheckPolicyRequest struct {
	// The ID of the associated parent policy.
	//
	// (The dependency hierarchy from lowest to highest is section, requirement, and standard.)
	//
	// example:
	//
	// 1000000000002
	DependentPolicyId *int64 `json:"DependentPolicyId,omitempty" xml:"DependentPolicyId,omitempty"`
	// The ID of the custom policy.
	//
	// >You can call the [ListCheckPolicies](~~ListCheckPolicies~~) operation to obtain this parameter.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1000000000001
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The name of the custom classification.
	//
	// example:
	//
	// testPolicyName
	PolicyShowName *string `json:"PolicyShowName,omitempty" xml:"PolicyShowName,omitempty"`
	// The policy classification type of the custom check item rule. Valid values:
	//
	// - **STANDARD**: Standard.
	//
	// - **REQUIREMENT**: Requirement.
	//
	// - **SECTION**: Section.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
	// The ID of the resource folder member accounts (Alibaba Cloud account).
	//
	// >You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the associated policy category. This parameter is required when PolicyType is set to STANDARD. Valid values:
	//
	// - **AISPM**: AI configuration management (AISPM).
	//
	// - **RISK**: Security risk.
	//
	// - **COMPLIANCE**: Compliance risk.
	//
	// example:
	//
	// AISPM
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateCheckPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCheckPolicyRequest) GoString() string {
	return s.String()
}

func (s *UpdateCheckPolicyRequest) GetDependentPolicyId() *int64 {
	return s.DependentPolicyId
}

func (s *UpdateCheckPolicyRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *UpdateCheckPolicyRequest) GetPolicyShowName() *string {
	return s.PolicyShowName
}

func (s *UpdateCheckPolicyRequest) GetPolicyType() *string {
	return s.PolicyType
}

func (s *UpdateCheckPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateCheckPolicyRequest) GetType() *string {
	return s.Type
}

func (s *UpdateCheckPolicyRequest) SetDependentPolicyId(v int64) *UpdateCheckPolicyRequest {
	s.DependentPolicyId = &v
	return s
}

func (s *UpdateCheckPolicyRequest) SetPolicyId(v int64) *UpdateCheckPolicyRequest {
	s.PolicyId = &v
	return s
}

func (s *UpdateCheckPolicyRequest) SetPolicyShowName(v string) *UpdateCheckPolicyRequest {
	s.PolicyShowName = &v
	return s
}

func (s *UpdateCheckPolicyRequest) SetPolicyType(v string) *UpdateCheckPolicyRequest {
	s.PolicyType = &v
	return s
}

func (s *UpdateCheckPolicyRequest) SetResourceDirectoryAccountId(v int64) *UpdateCheckPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateCheckPolicyRequest) SetType(v string) *UpdateCheckPolicyRequest {
	s.Type = &v
	return s
}

func (s *UpdateCheckPolicyRequest) Validate() error {
	return dara.Validate(s)
}
