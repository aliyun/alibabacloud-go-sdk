// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDashboardExecutionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAutoPinStatus(v string) *GetDashboardExecutionResponseBody
	GetAutoPinStatus() *string
	SetDeadlineAt(v int64) *GetDashboardExecutionResponseBody
	GetDeadlineAt() *int64
	SetError(v *GetDashboardExecutionResponseBodyError) *GetDashboardExecutionResponseBody
	GetError() *GetDashboardExecutionResponseBodyError
	SetExecutionId(v string) *GetDashboardExecutionResponseBody
	GetExecutionId() *string
	SetFinishedAt(v int64) *GetDashboardExecutionResponseBody
	GetFinishedAt() *int64
	SetGmtCreate(v int64) *GetDashboardExecutionResponseBody
	GetGmtCreate() *int64
	SetQueryId(v string) *GetDashboardExecutionResponseBody
	GetQueryId() *string
	SetRequestId(v string) *GetDashboardExecutionResponseBody
	GetRequestId() *string
	SetStatus(v string) *GetDashboardExecutionResponseBody
	GetStatus() *string
	SetVersion(v string) *GetDashboardExecutionResponseBody
	GetVersion() *string
}

type GetDashboardExecutionResponseBody struct {
	// This parameter is returned only when the execution is submitted with `AutoPin=true` (strictly read-only computation). Valid values: `PENDING`, `PINNED`, `SUPERSEDED`, and `FAILED`.
	//
	// example:
	//
	// PINNED
	AutoPinStatus *string `json:"AutoPinStatus,omitempty" xml:"AutoPinStatus,omitempty"`
	// The latest time by which the execution must be completed. The value is a UNIX timestamp in milliseconds. If the execution is not completed within this time limit, the status is `EXPIRED`.
	//
	// example:
	//
	// 1795140540000
	DeadlineAt *int64 `json:"DeadlineAt,omitempty" xml:"DeadlineAt,omitempty"`
	// The error details when the execution fails, is canceled, or times out. This parameter is empty or not returned if no error occurs.
	//
	// example:
	//
	// {"Code":"EXECUTION_EXPIRED","Message":"Dashboard Result execution deadline exceeded; run again to create a new Result","Retryable":false}
	Error *GetDashboardExecutionResponseBodyError `json:"Error,omitempty" xml:"Error,omitempty" type:"Struct"`
	// The unique identifier of the query execution.
	//
	// example:
	//
	// dqe_exampleOpaqueExecutionToken01
	ExecutionId *string `json:"ExecutionId,omitempty" xml:"ExecutionId,omitempty"`
	// The time when the execution reaches a terminal state. The value is a UNIX timestamp in milliseconds. This parameter is empty or not returned if the execution is not completed.
	//
	// example:
	//
	// 1795140270000
	FinishedAt *int64 `json:"FinishedAt,omitempty" xml:"FinishedAt,omitempty"`
	// The time when the execution record was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1795140240000
	GmtCreate *int64 `json:"GmtCreate,omitempty" xml:"GmtCreate,omitempty"`
	// The ID of the logical query that corresponds to the execution.
	//
	// example:
	//
	// q_revenue_daily
	QueryId *string `json:"QueryId,omitempty" xml:"QueryId,omitempty"`
	// The unique identity of the request. It is used for Tracing Analysis and troubleshooting.
	//
	// example:
	//
	// 0A1B2C3D-4E5F-6789-ABCD-EF0123456789
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The current execution status. Valid values: `QUEUED`, `RUNNING`, `SUCCEEDED`, `FAILED`, `CANCELLED`, and `EXPIRED`.
	//
	// example:
	//
	// SUCCEEDED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The dashboard version number specified when the execution was submitted.
	//
	// example:
	//
	// 2
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetDashboardExecutionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResponseBody) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResponseBody) GetAutoPinStatus() *string {
	return s.AutoPinStatus
}

func (s *GetDashboardExecutionResponseBody) GetDeadlineAt() *int64 {
	return s.DeadlineAt
}

func (s *GetDashboardExecutionResponseBody) GetError() *GetDashboardExecutionResponseBodyError {
	return s.Error
}

func (s *GetDashboardExecutionResponseBody) GetExecutionId() *string {
	return s.ExecutionId
}

func (s *GetDashboardExecutionResponseBody) GetFinishedAt() *int64 {
	return s.FinishedAt
}

func (s *GetDashboardExecutionResponseBody) GetGmtCreate() *int64 {
	return s.GmtCreate
}

func (s *GetDashboardExecutionResponseBody) GetQueryId() *string {
	return s.QueryId
}

func (s *GetDashboardExecutionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetDashboardExecutionResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetDashboardExecutionResponseBody) GetVersion() *string {
	return s.Version
}

func (s *GetDashboardExecutionResponseBody) SetAutoPinStatus(v string) *GetDashboardExecutionResponseBody {
	s.AutoPinStatus = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetDeadlineAt(v int64) *GetDashboardExecutionResponseBody {
	s.DeadlineAt = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetError(v *GetDashboardExecutionResponseBodyError) *GetDashboardExecutionResponseBody {
	s.Error = v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetExecutionId(v string) *GetDashboardExecutionResponseBody {
	s.ExecutionId = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetFinishedAt(v int64) *GetDashboardExecutionResponseBody {
	s.FinishedAt = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetGmtCreate(v int64) *GetDashboardExecutionResponseBody {
	s.GmtCreate = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetQueryId(v string) *GetDashboardExecutionResponseBody {
	s.QueryId = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetRequestId(v string) *GetDashboardExecutionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetStatus(v string) *GetDashboardExecutionResponseBody {
	s.Status = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) SetVersion(v string) *GetDashboardExecutionResponseBody {
	s.Version = &v
	return s
}

func (s *GetDashboardExecutionResponseBody) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetDashboardExecutionResponseBodyError struct {
	// The normalized diagnostic error code for the query execution failure. Valid values: `EXECUTION_EXPIRED`, `EXECUTION_CANCELLED`, `CONNECTOR_THROTTLED`, `CONNECTOR_TIMEOUT`, `CONNECTOR_ERROR`, `RESULT_SCHEMA_MISMATCH`, `RESULT_BUDGET_EXCEEDED`, and `EXECUTION_FAILED`.
	//
	// example:
	//
	// EXECUTION_EXPIRED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The human-readable description of the failure cause.
	//
	// example:
	//
	// Dashboard Result execution deadline exceeded; run again to create a new Result
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Indicates whether the error is a retryable fault. A value of `true` indicates that the error is retryable. A value of `false` indicates that you must modify the query or configuration.
	//
	// example:
	//
	// false
	Retryable *bool `json:"Retryable,omitempty" xml:"Retryable,omitempty"`
	// The raw error code from the upstream service.
	//
	// example:
	//
	// CONNECTOR_QUERY_TIMEOUT
	UpstreamCode *string `json:"UpstreamCode,omitempty" xml:"UpstreamCode,omitempty"`
}

func (s GetDashboardExecutionResponseBodyError) String() string {
	return dara.Prettify(s)
}

func (s GetDashboardExecutionResponseBodyError) GoString() string {
	return s.String()
}

func (s *GetDashboardExecutionResponseBodyError) GetCode() *string {
	return s.Code
}

func (s *GetDashboardExecutionResponseBodyError) GetMessage() *string {
	return s.Message
}

func (s *GetDashboardExecutionResponseBodyError) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetDashboardExecutionResponseBodyError) GetUpstreamCode() *string {
	return s.UpstreamCode
}

func (s *GetDashboardExecutionResponseBodyError) SetCode(v string) *GetDashboardExecutionResponseBodyError {
	s.Code = &v
	return s
}

func (s *GetDashboardExecutionResponseBodyError) SetMessage(v string) *GetDashboardExecutionResponseBodyError {
	s.Message = &v
	return s
}

func (s *GetDashboardExecutionResponseBodyError) SetRetryable(v bool) *GetDashboardExecutionResponseBodyError {
	s.Retryable = &v
	return s
}

func (s *GetDashboardExecutionResponseBodyError) SetUpstreamCode(v string) *GetDashboardExecutionResponseBodyError {
	s.UpstreamCode = &v
	return s
}

func (s *GetDashboardExecutionResponseBodyError) Validate() error {
	return dara.Validate(s)
}
