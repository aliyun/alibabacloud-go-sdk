// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardExecutionResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *GetDashboardExecutionResultRequest
	GetDashboardId() *string
	SetExecutionId(v string) *GetDashboardExecutionResultRequest
	GetExecutionId() *string
	SetMaxResults(v int32) *GetDashboardExecutionResultRequest
	GetMaxResults() *int32
	SetNextToken(v string) *GetDashboardExecutionResultRequest
	GetNextToken() *string
}

type GetDashboardExecutionResultRequest struct {
	// The unique identifier of the associated dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The query execution ID. This can be obtained from the `PinnedExecutionId` returned by `GetDashboard` when `IncludeContent=true`, or the `ExecutionId` returned by `ExecuteDashboardQueries`.
	//
	// This parameter is required.
	//
	// example:
	//
	// dqe_exampleOpaqueExecutionToken01
	ExecutionId *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
	// The maximum number of result rows to return per page. Valid values: 1 to 500. Default value: 100.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The `NextToken` (opaque pagination token) returned from the previous page. Do not specify this parameter for the first page query.
	//
	// example:
	//
	// eyJrIjoicmVzdWx0In0.0123456789abcdef012345
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s GetDashboardExecutionResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResultRequest) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResultRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *GetDashboardExecutionResultRequest) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *GetDashboardExecutionResultRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *GetDashboardExecutionResultRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *GetDashboardExecutionResultRequest) SetDashboardId(v string) *GetDashboardExecutionResultRequest {
	s.DashboardId = &v
	return s
}

func (s *GetDashboardExecutionResultRequest) SetExecutionId(v string) *GetDashboardExecutionResultRequest {
	s.ExecutionId = &v
	return s
}

func (s *GetDashboardExecutionResultRequest) SetMaxResults(v int32) *GetDashboardExecutionResultRequest {
	s.MaxResults = &v
	return s
}

func (s *GetDashboardExecutionResultRequest) SetNextToken(v string) *GetDashboardExecutionResultRequest {
	s.NextToken = &v
	return s
}

func (s *GetDashboardExecutionResultRequest) Validate() error {
	return dara.Validate(s)
}
