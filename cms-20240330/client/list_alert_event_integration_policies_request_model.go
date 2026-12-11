// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAlertEventIntegrationPoliciesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicyId(v string) *ListAlertEventIntegrationPoliciesRequest
	GetAlertEventIntegrationPolicyId() *string
	SetAlertEventIntegrationPolicyName(v string) *ListAlertEventIntegrationPoliciesRequest
	GetAlertEventIntegrationPolicyName() *string
	SetDirection(v string) *ListAlertEventIntegrationPoliciesRequest
	GetDirection() *string
	SetEnable(v bool) *ListAlertEventIntegrationPoliciesRequest
	GetEnable() *bool
	SetMaxResults(v int32) *ListAlertEventIntegrationPoliciesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListAlertEventIntegrationPoliciesRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListAlertEventIntegrationPoliciesRequest
	GetOrderBy() *string
	SetWorkspace(v string) *ListAlertEventIntegrationPoliciesRequest
	GetWorkspace() *string
}

type ListAlertEventIntegrationPoliciesRequest struct {
	// The ID of the integration.
	//
	// example:
	//
	// 123123123123123
	AlertEventIntegrationPolicyId *string `json:"alertEventIntegrationPolicyId,omitempty" xml:"alertEventIntegrationPolicyId,omitempty"`
	// The name of the integration.
	//
	// example:
	//
	// Integration name
	AlertEventIntegrationPolicyName *string `json:"alertEventIntegrationPolicyName,omitempty" xml:"alertEventIntegrationPolicyName,omitempty"`
	// The sort order. Valid values:
	//
	// - **asc**: Ascending order.
	//
	// - **desc**: Descending order.
	//
	// > A forward query indicates that the results are sorted in ascending chronological order.
	//
	// example:
	//
	// asc
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// Specifies whether the integration is enabled.
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The maximum number of records to return in a single request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// OCAQV0pBqldexv7EidbIZw==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The field by which to sort the results.
	//
	// example:
	//
	// enable
	OrderBy *string `json:"orderBy,omitempty" xml:"orderBy,omitempty"`
	// The name of the workspace.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListAlertEventIntegrationPoliciesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAlertEventIntegrationPoliciesRequest) GoString() string {
	return s.String()
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetAlertEventIntegrationPolicyId() *string {
	return s.AlertEventIntegrationPolicyId
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetAlertEventIntegrationPolicyName() *string {
	return s.AlertEventIntegrationPolicyName
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetEnable() *bool {
	return s.Enable
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListAlertEventIntegrationPoliciesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetAlertEventIntegrationPolicyId(v string) *ListAlertEventIntegrationPoliciesRequest {
	s.AlertEventIntegrationPolicyId = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetAlertEventIntegrationPolicyName(v string) *ListAlertEventIntegrationPoliciesRequest {
	s.AlertEventIntegrationPolicyName = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetDirection(v string) *ListAlertEventIntegrationPoliciesRequest {
	s.Direction = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetEnable(v bool) *ListAlertEventIntegrationPoliciesRequest {
	s.Enable = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetMaxResults(v int32) *ListAlertEventIntegrationPoliciesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetNextToken(v string) *ListAlertEventIntegrationPoliciesRequest {
	s.NextToken = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetOrderBy(v string) *ListAlertEventIntegrationPoliciesRequest {
	s.OrderBy = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) SetWorkspace(v string) *ListAlertEventIntegrationPoliciesRequest {
	s.Workspace = &v
	return s
}

func (s *ListAlertEventIntegrationPoliciesRequest) Validate() error {
	return dara.Validate(s)
}
