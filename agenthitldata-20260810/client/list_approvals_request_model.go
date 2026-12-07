// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListApprovalsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListApprovalsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListApprovalsRequest
	GetNextToken() *string
	SetStatusFilter(v string) *ListApprovalsRequest
	GetStatusFilter() *string
	SetViewType(v string) *ListApprovalsRequest
	GetViewType() *string
}

type ListApprovalsRequest struct {
	// The maximum number of approvals to return per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token. Omit this parameter for the first query. For subsequent queries, pass the NextToken value returned from the previous page as is. If you change the region, account, caller principal, query view, or status filter, restart the query from the first page. The example is desensitized.
	//
	// example:
	//
	// QVJDLnsiYmVmb3Jl****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The status filter for approvals. If you omit this parameter, approvals of all statuses are queried. Valid values:
	//
	// - PENDING: The approval is pending.
	//
	// - APPROVED: The approval has been approved.
	//
	// - REJECTED: The approval has been rejected.
	//
	// - RECALLED: The approval has been recalled.
	//
	// - EXPIRED: The approval has expired.
	//
	// example:
	//
	// PENDING
	StatusFilter *string `json:"StatusFilter,omitempty" xml:"StatusFilter,omitempty"`
	// The query view. Valid values:
	//
	// - MyApprovals: Queries approvals initiated by the current principal.
	//
	// - MyAssignedApprovals: Queries approvals assigned to the current principal.
	//
	// - AllApprovals: Queries all approvals of the current tenant. Requires appropriate permissions.
	//
	// This parameter is required.
	//
	// example:
	//
	// MyApprovals
	ViewType *string `json:"ViewType,omitempty" xml:"ViewType,omitempty"`
}

func (s ListApprovalsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListApprovalsRequest) GoString() string {
	return s.String()
}

func (s *ListApprovalsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListApprovalsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListApprovalsRequest) GetStatusFilter() *string {
	return s.StatusFilter
}

func (s *ListApprovalsRequest) GetViewType() *string {
	return s.ViewType
}

func (s *ListApprovalsRequest) SetMaxResults(v int32) *ListApprovalsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListApprovalsRequest) SetNextToken(v string) *ListApprovalsRequest {
	s.NextToken = &v
	return s
}

func (s *ListApprovalsRequest) SetStatusFilter(v string) *ListApprovalsRequest {
	s.StatusFilter = &v
	return s
}

func (s *ListApprovalsRequest) SetViewType(v string) *ListApprovalsRequest {
	s.ViewType = &v
	return s
}

func (s *ListApprovalsRequest) Validate() error {
	return dara.Validate(s)
}
