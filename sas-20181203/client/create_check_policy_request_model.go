// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCheckPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDependentPolicyId(v int64) *CreateCheckPolicyRequest
	GetDependentPolicyId() *int64
	SetPolicyShowName(v string) *CreateCheckPolicyRequest
	GetPolicyShowName() *string
	SetPolicyType(v string) *CreateCheckPolicyRequest
	GetPolicyType() *string
	SetResourceDirectoryAccountId(v int64) *CreateCheckPolicyRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *CreateCheckPolicyRequest
	GetType() *string
}

type CreateCheckPolicyRequest struct {
	// The ID of the associated parent policy.
	//
	//
	//
	// (The dependency hierarchy from lowest to highest is section > requirement > standard.)
	//
	// example:
	//
	// 123
	DependentPolicyId *int64 `json:"DependentPolicyId,omitempty" xml:"DependentPolicyId,omitempty"`
	// The name of the custom policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// TestPolicyName
	PolicyShowName *string `json:"PolicyShowName,omitempty" xml:"PolicyShowName,omitempty"`
	// The policy classification type of the custom check item rule. Valid values:
	//
	// - **STANDARD**: Adds a standard.
	//
	// - **REQUIREMENT**: Adds a requirement.
	//
	// - **SECTION**: Adds a section.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to retrieve this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the associated policy category. This parameter is required when PolicyType is set to STANDARD. Valid values:
	//
	// - **AISPM**: AI configuration management (AISPM).
	//
	// - **IDENTITY_PERMISSION**: Identity and permission management (CIEM).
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

func (s CreateCheckPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCheckPolicyRequest) GoString() string {
	return s.String()
}

func (s *CreateCheckPolicyRequest) GetDependentPolicyId() *int64 {
	return s.DependentPolicyId
}

func (s *CreateCheckPolicyRequest) GetPolicyShowName() *string {
	return s.PolicyShowName
}

func (s *CreateCheckPolicyRequest) GetPolicyType() *string {
	return s.PolicyType
}

func (s *CreateCheckPolicyRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateCheckPolicyRequest) GetType() *string {
	return s.Type
}

func (s *CreateCheckPolicyRequest) SetDependentPolicyId(v int64) *CreateCheckPolicyRequest {
	s.DependentPolicyId = &v
	return s
}

func (s *CreateCheckPolicyRequest) SetPolicyShowName(v string) *CreateCheckPolicyRequest {
	s.PolicyShowName = &v
	return s
}

func (s *CreateCheckPolicyRequest) SetPolicyType(v string) *CreateCheckPolicyRequest {
	s.PolicyType = &v
	return s
}

func (s *CreateCheckPolicyRequest) SetResourceDirectoryAccountId(v int64) *CreateCheckPolicyRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateCheckPolicyRequest) SetType(v string) *CreateCheckPolicyRequest {
	s.Type = &v
	return s
}

func (s *CreateCheckPolicyRequest) Validate() error {
	return dara.Validate(s)
}
