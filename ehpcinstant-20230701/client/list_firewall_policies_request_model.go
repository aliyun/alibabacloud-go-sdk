// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFirewallPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilter(v *ListFirewallPoliciesRequestFilter) *ListFirewallPoliciesRequest
	GetFilter() *ListFirewallPoliciesRequestFilter
	SetPageNumber(v int32) *ListFirewallPoliciesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListFirewallPoliciesRequest
	GetPageSize() *int32
}

type ListFirewallPoliciesRequest struct {
	// The filter conditions for the query.
	Filter *ListFirewallPoliciesRequestFilter `json:"Filter,omitempty" xml:"Filter,omitempty" type:"Struct"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return on each page for a paging query. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s ListFirewallPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFirewallPoliciesRequest) GoString() string {
	return s.String()
}

func (s *ListFirewallPoliciesRequest) GetFilter() *ListFirewallPoliciesRequestFilter {
	return s.Filter
}

func (s *ListFirewallPoliciesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListFirewallPoliciesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListFirewallPoliciesRequest) SetFilter(v *ListFirewallPoliciesRequestFilter) *ListFirewallPoliciesRequest {
	s.Filter = v
	return s
}

func (s *ListFirewallPoliciesRequest) SetPageNumber(v int32) *ListFirewallPoliciesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListFirewallPoliciesRequest) SetPageSize(v int32) *ListFirewallPoliciesRequest {
	s.PageSize = &v
	return s
}

func (s *ListFirewallPoliciesRequest) Validate() error {
	if s.Filter != nil {
		if err := s.Filter.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListFirewallPoliciesRequestFilter struct {
	// The ID of the firewall policy.
	//
	// example:
	//
	// fw-xxx
	FirewallPolicyId *string `json:"FirewallPolicyId,omitempty" xml:"FirewallPolicyId,omitempty"`
	// The name of the firewall.
	//
	// example:
	//
	// firewall1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s ListFirewallPoliciesRequestFilter) String() string {
	return dara.Prettify(s)
}

func (s ListFirewallPoliciesRequestFilter) GoString() string {
	return s.String()
}

func (s *ListFirewallPoliciesRequestFilter) GetFirewallPolicyId() *string {
	return s.FirewallPolicyId
}

func (s *ListFirewallPoliciesRequestFilter) GetName() *string {
	return s.Name
}

func (s *ListFirewallPoliciesRequestFilter) SetFirewallPolicyId(v string) *ListFirewallPoliciesRequestFilter {
	s.FirewallPolicyId = &v
	return s
}

func (s *ListFirewallPoliciesRequestFilter) SetName(v string) *ListFirewallPoliciesRequestFilter {
	s.Name = &v
	return s
}

func (s *ListFirewallPoliciesRequestFilter) Validate() error {
	return dara.Validate(s)
}
