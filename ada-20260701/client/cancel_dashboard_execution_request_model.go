// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelDashboardExecutionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDashboardId(v string) *CancelDashboardExecutionRequest
	GetDashboardId() *string
	SetExecutionId(v string) *CancelDashboardExecutionRequest
	GetExecutionId() *string
}

type CancelDashboardExecutionRequest struct {
	// The unique identifier of the dashboard.
	//
	// This parameter is required.
	//
	// example:
	//
	// dash_0123456789abcdef0123456789abcdef
	DashboardId *string `json:"DashboardId,omitempty" xml:"DashboardId,omitempty"`
	// The ID of the query execution to be canceled.
	//
	// This parameter is required.
	//
	// example:
	//
	// dqe_exampleOpaqueExecutionToken01
	ExecutionId *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
}

func (s CancelDashboardExecutionRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelDashboardExecutionRequest) GoString() string {
	return s.String()
}

func (s *CancelDashboardExecutionRequest) GetDashboardId() *string {
	return s.DashboardId
}

func (s *CancelDashboardExecutionRequest) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *CancelDashboardExecutionRequest) SetDashboardId(v string) *CancelDashboardExecutionRequest {
	s.DashboardId = &v
	return s
}

func (s *CancelDashboardExecutionRequest) SetExecutionId(v string) *CancelDashboardExecutionRequest {
	s.ExecutionId = &v
	return s
}

func (s *CancelDashboardExecutionRequest) Validate() error {
	return dara.Validate(s)
}
