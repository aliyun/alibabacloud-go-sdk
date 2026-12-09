// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCheckPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageInfo(v *ListCheckPoliciesResponseBodyPageInfo) *ListCheckPoliciesResponseBody
	GetPageInfo() *ListCheckPoliciesResponseBodyPageInfo
	SetPolicies(v []*ListCheckPoliciesResponseBodyPolicies) *ListCheckPoliciesResponseBody
	GetPolicies() []*ListCheckPoliciesResponseBodyPolicies
	SetRequestId(v string) *ListCheckPoliciesResponseBody
	GetRequestId() *string
}

type ListCheckPoliciesResponseBody struct {
	// The pagination information of the query result.
	PageInfo *ListCheckPoliciesResponseBodyPageInfo `json:"PageInfo,omitempty" xml:"PageInfo,omitempty" type:"Struct"`
	// The list of policies.
	Policies []*ListCheckPoliciesResponseBodyPolicies `json:"Policies,omitempty" xml:"Policies,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// ADE57832-9666-511C-9A80-B87DE2E8****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListCheckPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListCheckPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *ListCheckPoliciesResponseBody) GetPageInfo() *ListCheckPoliciesResponseBodyPageInfo {
	return s.PageInfo
}

func (s *ListCheckPoliciesResponseBody) GetPolicies() []*ListCheckPoliciesResponseBodyPolicies {
	return s.Policies
}

func (s *ListCheckPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListCheckPoliciesResponseBody) SetPageInfo(v *ListCheckPoliciesResponseBodyPageInfo) *ListCheckPoliciesResponseBody {
	s.PageInfo = v
	return s
}

func (s *ListCheckPoliciesResponseBody) SetPolicies(v []*ListCheckPoliciesResponseBodyPolicies) *ListCheckPoliciesResponseBody {
	s.Policies = v
	return s
}

func (s *ListCheckPoliciesResponseBody) SetRequestId(v string) *ListCheckPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListCheckPoliciesResponseBody) Validate() error {
	if s.PageInfo != nil {
		if err := s.PageInfo.Validate(); err != nil {
			return err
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

type ListCheckPoliciesResponseBodyPageInfo struct {
	// The number of data entries displayed on the current page during paging in a paged query.
	//
	// example:
	//
	// 20
	Count *string `json:"Count,omitempty" xml:"Count,omitempty"`
	// The current page number.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The maximum number of data entries displayed per page during paging in a paged query.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of policies returned.
	//
	// example:
	//
	// 69
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListCheckPoliciesResponseBodyPageInfo) String() string {
	return dara.Prettify(s)
}

func (s ListCheckPoliciesResponseBodyPageInfo) GoString() string {
	return s.String()
}

func (s *ListCheckPoliciesResponseBodyPageInfo) GetCount() *string {
	return s.Count
}

func (s *ListCheckPoliciesResponseBodyPageInfo) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListCheckPoliciesResponseBodyPageInfo) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCheckPoliciesResponseBodyPageInfo) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListCheckPoliciesResponseBodyPageInfo) SetCount(v string) *ListCheckPoliciesResponseBodyPageInfo {
	s.Count = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPageInfo) SetCurrentPage(v int32) *ListCheckPoliciesResponseBodyPageInfo {
	s.CurrentPage = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPageInfo) SetPageSize(v int32) *ListCheckPoliciesResponseBodyPageInfo {
	s.PageSize = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPageInfo) SetTotalCount(v int32) *ListCheckPoliciesResponseBodyPageInfo {
	s.TotalCount = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPageInfo) Validate() error {
	return dara.Validate(s)
}

type ListCheckPoliciesResponseBodyPolicies struct {
	// The source type of the Threat Detection Service check item. Valid values:
	//
	// - **CUSTOM**: user-defined.
	//
	// - **SYSTEM**: predefined by Threat Detection Service.
	//
	// example:
	//
	// CUSTOM
	CheckType *string `json:"CheckType,omitempty" xml:"CheckType,omitempty"`
	// The ID of the associated parent policy.
	//
	// The dependency hierarchy from lowest to highest is section > requirement > standard.
	//
	// example:
	//
	// 100000000002
	DependentPolicyId *int64 `json:"DependentPolicyId,omitempty" xml:"DependentPolicyId,omitempty"`
	// The ID of the policy.
	//
	// example:
	//
	// 100000000001
	PolicyId *int64 `json:"PolicyId,omitempty" xml:"PolicyId,omitempty"`
	// The name of the custom policy.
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
	// example:
	//
	// STANDARD
	PolicyType *string `json:"PolicyType,omitempty" xml:"PolicyType,omitempty"`
	// The name of the associated policy category. This parameter is required when PolicyType is set to STANDARD. Valid values:
	//
	// - **AISPM**: AI security posture management (AI-SPM).
	//
	// - **KISPM**: Kubernetes security posture management (KSPM).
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

func (s ListCheckPoliciesResponseBodyPolicies) String() string {
	return dara.Prettify(s)
}

func (s ListCheckPoliciesResponseBodyPolicies) GoString() string {
	return s.String()
}

func (s *ListCheckPoliciesResponseBodyPolicies) GetCheckType() *string {
	return s.CheckType
}

func (s *ListCheckPoliciesResponseBodyPolicies) GetDependentPolicyId() *int64 {
	return s.DependentPolicyId
}

func (s *ListCheckPoliciesResponseBodyPolicies) GetPolicyId() *int64 {
	return s.PolicyId
}

func (s *ListCheckPoliciesResponseBodyPolicies) GetPolicyShowName() *string {
	return s.PolicyShowName
}

func (s *ListCheckPoliciesResponseBodyPolicies) GetPolicyType() *string {
	return s.PolicyType
}

func (s *ListCheckPoliciesResponseBodyPolicies) GetType() *string {
	return s.Type
}

func (s *ListCheckPoliciesResponseBodyPolicies) SetCheckType(v string) *ListCheckPoliciesResponseBodyPolicies {
	s.CheckType = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPolicies) SetDependentPolicyId(v int64) *ListCheckPoliciesResponseBodyPolicies {
	s.DependentPolicyId = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPolicies) SetPolicyId(v int64) *ListCheckPoliciesResponseBodyPolicies {
	s.PolicyId = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPolicies) SetPolicyShowName(v string) *ListCheckPoliciesResponseBodyPolicies {
	s.PolicyShowName = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPolicies) SetPolicyType(v string) *ListCheckPoliciesResponseBodyPolicies {
	s.PolicyType = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPolicies) SetType(v string) *ListCheckPoliciesResponseBodyPolicies {
	s.Type = &v
	return s
}

func (s *ListCheckPoliciesResponseBodyPolicies) Validate() error {
	return dara.Validate(s)
}
