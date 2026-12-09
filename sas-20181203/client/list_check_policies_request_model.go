// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCheckTypes(v []*string) *ListCheckPoliciesRequest
	GetCheckTypes() []*string
	SetCurrentPage(v int32) *ListCheckPoliciesRequest
	GetCurrentPage() *int32
	SetDependentPolicyId(v int64) *ListCheckPoliciesRequest
	GetDependentPolicyId() *int64
	SetLang(v string) *ListCheckPoliciesRequest
	GetLang() *string
	SetPageSize(v int32) *ListCheckPoliciesRequest
	GetPageSize() *int32
	SetPolicyId(v int64) *ListCheckPoliciesRequest
	GetPolicyId() *int64
	SetPolicyShowName(v string) *ListCheckPoliciesRequest
	GetPolicyShowName() *string
	SetPolicyType(v string) *ListCheckPoliciesRequest
	GetPolicyType() *string
	SetResourceDirectoryAccountId(v int64) *ListCheckPoliciesRequest
	GetResourceDirectoryAccountId() *int64
	SetType(v string) *ListCheckPoliciesRequest
	GetType() *string
}

type ListCheckPoliciesRequest struct {
	// The types of policies to query. By default, both custom and system predefined policies are queried.
	CheckTypes []*string `json:"CheckTypes,omitempty" xml:"CheckTypes,omitempty" type:"Repeated"`
	// The page number of the page to return. Pages start from page **1**. Default value: **1**.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The ID of the associated parent policy.
	//
	// The dependency hierarchy from lowest to highest is section > requirement > standard.
	//
	// example:
	//
	// 1000000000002
	DependentPolicyId *int64 `json:"DependentPolicyId,omitempty" xml:"DependentPolicyId,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of check item entries displayed per page during paging in a paged query. Default value: **50**, which indicates that 50 check item entries are displayed per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the added classification setting.
	//
	// example:
	//
	// 1000000000001
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The name of the added classification setting.
	//
	// example:
	//
	// testPolicyName
	PolicyShowName *string `json:"PolicyShowName,omitempty" xml:"PolicyShowName,omitempty"`
	// The policy type of the custom check item rule. Valid values:
	//
	// - **STANDARD**: standard.
	//
	// - **REQUIREMENT**: requirement.
	//
	// - **SECTION**: section.
	//
	// This parameter is required.
	//
	// example:
	//
	// STANDARD
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the associated policy category. This parameter is required when PolicyType is set to STANDARD. Valid values:
	//
	// - **AISPM**: AI security posture management (AI-SPM).
	//
	// - **IDENTITY_PERMISSION**: identity and permission management (CIEM).
	//
	// - **RISK**: security risk.
	//
	// - **COMPLIANCE**: compliance risk.
	//
	// example:
	//
	// AISPM
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListCheckPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCheckPoliciesRequest) GoString() string {
	return s.String()
}

func (s *ListCheckPoliciesRequest) GetCheckTypes() []*string {
	return s.CheckTypes
}

func (s *ListCheckPoliciesRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCheckPoliciesRequest) GetDependentPolicyId() *int64 {
	return s.DependentPolicyId
}

func (s *ListCheckPoliciesRequest) GetLang() *string {
	return s.Lang
}

func (s *ListCheckPoliciesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckPoliciesRequest) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *ListCheckPoliciesRequest) GetPolicyShowName() *string {
	return s.PolicyShowName
}

func (s *ListCheckPoliciesRequest) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ListCheckPoliciesRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListCheckPoliciesRequest) GetType() *string {
	return s.Type
}

func (s *ListCheckPoliciesRequest) SetCheckTypes(v []*string) *ListCheckPoliciesRequest {
	s.CheckTypes = v
	return s
}

func (s *ListCheckPoliciesRequest) SetCurrentPage(v int32) *ListCheckPoliciesRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetDependentPolicyId(v int64) *ListCheckPoliciesRequest {
	s.DependentPolicyId = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetLang(v string) *ListCheckPoliciesRequest {
	s.Lang = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetPageSize(v int32) *ListCheckPoliciesRequest {
	s.PageSize = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetPolicyId(v int64) *ListCheckPoliciesRequest {
	s.PolicyId = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetPolicyShowName(v string) *ListCheckPoliciesRequest {
	s.PolicyShowName = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetPolicyType(v string) *ListCheckPoliciesRequest {
	s.PolicyType = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetResourceDirectoryAccountId(v int64) *ListCheckPoliciesRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListCheckPoliciesRequest) SetType(v string) *ListCheckPoliciesRequest {
	s.Type = &v
	return s
}

func (s *ListCheckPoliciesRequest) Validate() error {
	return dara.Validate(s)
}
