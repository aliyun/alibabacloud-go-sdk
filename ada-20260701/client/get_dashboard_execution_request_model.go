// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardExecutionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *GetDashboardExecutionRequest
	GetDashboardId() *string
	SetExecutionId(v string) *GetDashboardExecutionRequest
	GetExecutionId() *string
}

type GetDashboardExecutionRequest struct {
	// The unique identifier of the dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The ID of the query execution returned by `ExecuteDashboardQueries`.
	//
	// This parameter is required.
	//
	// example:
	//
	// dqe_exampleOpaqueExecutionToken01
	ExecutionId *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
}

func (s GetDashboardExecutionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionRequest) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *GetDashboardExecutionRequest) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *GetDashboardExecutionRequest) SetDashboardId(v string) *GetDashboardExecutionRequest {
	s.DashboardId = &v
	return s
}

func (s *GetDashboardExecutionRequest) SetExecutionId(v string) *GetDashboardExecutionRequest {
	s.ExecutionId = &v
	return s
}

func (s *GetDashboardExecutionRequest) Validate() error {
	return dara.Validate(s)
}
