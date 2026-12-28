// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEscalationPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *ListEscalationPoliciesRequest
	GetDirection() *string
	SetEnable(v bool) *ListEscalationPoliciesRequest
	GetEnable() *bool
	SetMaxResults(v int32) *ListEscalationPoliciesRequest
	GetMaxResults() *int32
	SetName(v string) *ListEscalationPoliciesRequest
	GetName() *string
	SetNextToken(v string) *ListEscalationPoliciesRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListEscalationPoliciesRequest
	GetOrderBy() *string
	SetUuid(v string) *ListEscalationPoliciesRequest
	GetUuid() *string
	SetWorkspace(v string) *ListEscalationPoliciesRequest
	GetWorkspace() *string
}

type ListEscalationPoliciesRequest struct {
	// The sort order. Valid values: asc for ascending order and desc for descending order. If this parameter is not specified, the results are sorted in descending order.
	//
	// example:
	//
	// desc
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// Filters the results by the enabling status of the policy. A value of true indicates that the policy is enabled, and a value of false indicates that the policy is disabled. If this parameter is not specified, the policies are not filtered by enabling status.
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The maximum number of policies to return per request. Default value: 20. If you specify a non-positive number, the value 20 is used. If you specify a number greater than 100, the value 100 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// Filters the alert escalation policies by name using fuzzy match.
	//
	// example:
	//
	// Production alert
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination token. You can leave this parameter empty for the first query. To query the next page, pass the nextToken value returned in the previous response.
	//
	// example:
	//
	// ZXhhbXBsZS1jdXJzb3ItMQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The field by which to sort the results. Valid values: createTime for creation time, updateTime for update time, and enable for enabling status. If this parameter is not specified, the results are sorted by creation time.
	//
	// example:
	//
	// updateTime
	OrderBy *string `json:"orderBy,omitempty" xml:"orderBy,omitempty"`
	// The ID of the alert escalation policy. Filters the alert escalation policies by ID using exact match.
	//
	// example:
	//
	// 8592ef6129ce4fd7acb03584b51c726e
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
	// The name of the workspace to query.
	//
	// example:
	//
	// my-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListEscalationPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEscalationPoliciesRequest) GoString() string {
	return s.String()
}

func (s *ListEscalationPoliciesRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListEscalationPoliciesRequest) GetEnable() *bool {
	return s.Enable
}

func (s *ListEscalationPoliciesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEscalationPoliciesRequest) GetName() *string {
	return s.Name
}

func (s *ListEscalationPoliciesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEscalationPoliciesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListEscalationPoliciesRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListEscalationPoliciesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListEscalationPoliciesRequest) SetDirection(v string) *ListEscalationPoliciesRequest {
	s.Direction = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetEnable(v bool) *ListEscalationPoliciesRequest {
	s.Enable = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetMaxResults(v int32) *ListEscalationPoliciesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetName(v string) *ListEscalationPoliciesRequest {
	s.Name = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetNextToken(v string) *ListEscalationPoliciesRequest {
	s.NextToken = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetOrderBy(v string) *ListEscalationPoliciesRequest {
	s.OrderBy = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetUuid(v string) *ListEscalationPoliciesRequest {
	s.Uuid = &v
	return s
}

func (s *ListEscalationPoliciesRequest) SetWorkspace(v string) *ListEscalationPoliciesRequest {
	s.Workspace = &v
	return s
}

func (s *ListEscalationPoliciesRequest) Validate() error {
	return dara.Validate(s)
}
