// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFirewallPoliciesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFirewallPolicies(v []*ListFirewallPoliciesResponseBodyFirewallPolicies) *ListFirewallPoliciesResponseBody
	GetFirewallPolicies() []*ListFirewallPoliciesResponseBodyFirewallPolicies
	SetPageNumber(v int32) *ListFirewallPoliciesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListFirewallPoliciesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListFirewallPoliciesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListFirewallPoliciesResponseBody
	GetTotalCount() *int32
}

type ListFirewallPoliciesResponseBody struct {
	// The firewall policy array.
	FirewallPolicies []*ListFirewallPoliciesResponseBodyFirewallPolicies `json:"FirewallPolicies,omitempty" xml:"FirewallPolicies,omitempty" type:"Repeated"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that meet the query conditions. This parameter is optional and is not returned by default.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListFirewallPoliciesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListFirewallPoliciesResponseBody) GoString() string {
	return s.String()
}

func (s *ListFirewallPoliciesResponseBody) GetFirewallPolicies() []*ListFirewallPoliciesResponseBodyFirewallPolicies {
	return s.FirewallPolicies
}

func (s *ListFirewallPoliciesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListFirewallPoliciesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFirewallPoliciesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListFirewallPoliciesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListFirewallPoliciesResponseBody) SetFirewallPolicies(v []*ListFirewallPoliciesResponseBodyFirewallPolicies) *ListFirewallPoliciesResponseBody {
	s.FirewallPolicies = v
	return s
}

func (s *ListFirewallPoliciesResponseBody) SetPageNumber(v int32) *ListFirewallPoliciesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListFirewallPoliciesResponseBody) SetPageSize(v int32) *ListFirewallPoliciesResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListFirewallPoliciesResponseBody) SetRequestId(v string) *ListFirewallPoliciesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListFirewallPoliciesResponseBody) SetTotalCount(v int32) *ListFirewallPoliciesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListFirewallPoliciesResponseBody) Validate() error {
	if s.FirewallPolicies != nil {
		for _, item := range s.FirewallPolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListFirewallPoliciesResponseBodyFirewallPolicies struct {
	// The time when the firewall policy was created.
	//
	// example:
	//
	// 2026-11-25 16:25:31
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the firewall policy.
	//
	// example:
	//
	// firewall1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the firewall policy.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
	// The firewall policy name.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the firewall policy.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The time when the firewall policy was updated.
	//
	// example:
	//
	// 2026-11-25 16:25:31
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s ListFirewallPoliciesResponseBodyFirewallPolicies) String() string {
	return dara.Prettify(s)
}

func (s ListFirewallPoliciesResponseBodyFirewallPolicies) GoString() string {
	return s.String()
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) GetDescription() *string {
	return s.Description
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) GetName() *string {
	return s.Name
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) GetStatus() *string {
	return s.Status
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) SetCreateTime(v string) *ListFirewallPoliciesResponseBodyFirewallPolicies {
	s.CreateTime = &v
	return s
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) SetDescription(v string) *ListFirewallPoliciesResponseBodyFirewallPolicies {
	s.Description = &v
	return s
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) SetFirewallPolicyId(v string) *ListFirewallPoliciesResponseBodyFirewallPolicies {
	s.FirewallPolicyId = &v
	return s
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) SetName(v string) *ListFirewallPoliciesResponseBodyFirewallPolicies {
	s.Name = &v
	return s
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) SetStatus(v string) *ListFirewallPoliciesResponseBodyFirewallPolicies {
	s.Status = &v
	return s
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) SetUpdateTime(v string) *ListFirewallPoliciesResponseBodyFirewallPolicies {
	s.UpdateTime = &v
	return s
}

func (s *ListFirewallPoliciesResponseBodyFirewallPolicies) Validate() error {
	return dara.Validate(s)
}
