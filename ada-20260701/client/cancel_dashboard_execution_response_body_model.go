// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelDashboardExecutionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CancelDashboardExecutionResponseBody
	GetRequestId() *string
	SetStatus(v string) *CancelDashboardExecutionResponseBody
	GetStatus() *string
}

type CancelDashboardExecutionResponseBody struct {
	// The unique identity of the request. You can use this ID for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The acceptance status of the cancellation request. Valid values: `CANCELLED` (the job is still in the queue and has been directly marked as canceled locally), `CANCELLING` (the cancellation request has been accepted but termination is not yet confirmed, which includes cases where the cancellation command has been sent to the upstream data source, the job is in the result writing phase, or the queue status is undergoing concurrent transitions), and `ALREADY_FINISHED` (the job has already finished).
	//
	// example:
	//
	// CANCELLING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CancelDashboardExecutionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelDashboardExecutionResponseBody) GoString() string {
	return s.String()
}

func (s *CancelDashboardExecutionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelDashboardExecutionResponseBody) GetStatus() *string {
	return s.Status
}

func (s *CancelDashboardExecutionResponseBody) SetRequestId(v string) *CancelDashboardExecutionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelDashboardExecutionResponseBody) SetStatus(v string) *CancelDashboardExecutionResponseBody {
	s.Status = &v
	return s
}

func (s *CancelDashboardExecutionResponseBody) Validate() error {
	return dara.Validate(s)
}
