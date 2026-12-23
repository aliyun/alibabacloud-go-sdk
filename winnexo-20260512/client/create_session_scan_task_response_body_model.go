// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBlockedReason(v string) *CreateSessionScanTaskResponseBody
	GetBlockedReason() *string
	SetCode(v string) *CreateSessionScanTaskResponseBody
	GetCode() *string
	SetDefinitionId(v string) *CreateSessionScanTaskResponseBody
	GetDefinitionId() *string
	SetExecution(v *CreateSessionScanTaskResponseBodyExecution) *CreateSessionScanTaskResponseBody
	GetExecution() *CreateSessionScanTaskResponseBodyExecution
	SetMessage(v string) *CreateSessionScanTaskResponseBody
	GetMessage() *string
	SetNextRunAt(v string) *CreateSessionScanTaskResponseBody
	GetNextRunAt() *string
	SetRequestId(v string) *CreateSessionScanTaskResponseBody
	GetRequestId() *string
	SetScheduleEnabled(v bool) *CreateSessionScanTaskResponseBody
	GetScheduleEnabled() *bool
	SetVersion(v int32) *CreateSessionScanTaskResponseBody
	GetVersion() *int32
}

type CreateSessionScanTaskResponseBody struct {
	// The identifier of the reason why the current operation cannot be performed. This field is empty when the operation is allowed.
	//
	// example:
	//
	// ANALYSIS_RESULT_NOT_READY
	BlockedReason *string `json:"blockedReason,omitempty" xml:"blockedReason,omitempty"`
	// The business status code. A value of 200 indicates success. A failure returns a backend error code, such as ERR.	- or InvalidParameter.*.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The task definition ID. This ID is returned by the create or list tasks operation and is a positive integer in string format.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The initial execution information returned when the task is created and run immediately.
	//
	// example:
	//
	// {"taskKey":"SCAN-20261214-0123456789ab","status":"SUCCESS","dispatchStatus":"SUBMITTED"}
	Execution *CreateSessionScanTaskResponseBodyExecution `json:"execution,omitempty" xml:"execution,omitempty" type:"Struct"`
	// The error description. This field is empty when the operation is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The next scheduled execution time in UTC. This field is empty when the schedule is disabled.
	//
	// example:
	//
	// 2026-12-21T01:00:00Z
	NextRunAt *string `json:"nextRunAt,omitempty" xml:"nextRunAt,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the schedule is enabled. Scheduled executions are not triggered when the schedule is disabled.
	//
	// example:
	//
	// false
	ScheduleEnabled *bool `json:"scheduleEnabled,omitempty" xml:"scheduleEnabled,omitempty"`
	// The current task version. Pass the version number returned by the most recent query when you update the task.
	//
	// example:
	//
	// 1
	Version *int32 `json:"version,omitempty" xml:"version,omitempty"`
}

func (s CreateSessionScanTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskResponseBody) GetBlockedReason() *string {
	return s.BlockedReason
}

func (s *CreateSessionScanTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateSessionScanTaskResponseBody) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *CreateSessionScanTaskResponseBody) GetExecution() *CreateSessionScanTaskResponseBodyExecution {
	return s.Execution
}

func (s *CreateSessionScanTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateSessionScanTaskResponseBody) GetNextRunAt() *string {
	return s.NextRunAt
}

func (s *CreateSessionScanTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSessionScanTaskResponseBody) GetScheduleEnabled() *bool {
	return s.ScheduleEnabled
}

func (s *CreateSessionScanTaskResponseBody) GetVersion() *int32 {
	return s.Version
}

func (s *CreateSessionScanTaskResponseBody) SetBlockedReason(v string) *CreateSessionScanTaskResponseBody {
	s.BlockedReason = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetCode(v string) *CreateSessionScanTaskResponseBody {
	s.Code = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetDefinitionId(v string) *CreateSessionScanTaskResponseBody {
	s.DefinitionId = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetExecution(v *CreateSessionScanTaskResponseBodyExecution) *CreateSessionScanTaskResponseBody {
	s.Execution = v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetMessage(v string) *CreateSessionScanTaskResponseBody {
	s.Message = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetNextRunAt(v string) *CreateSessionScanTaskResponseBody {
	s.NextRunAt = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetRequestId(v string) *CreateSessionScanTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetScheduleEnabled(v bool) *CreateSessionScanTaskResponseBody {
	s.ScheduleEnabled = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) SetVersion(v int32) *CreateSessionScanTaskResponseBody {
	s.Version = &v
	return s
}

func (s *CreateSessionScanTaskResponseBody) Validate() error {
	if s.Execution != nil {
		if err := s.Execution.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSessionScanTaskResponseBodyExecution struct {
	// The scheduling and delivery status. This status changes asynchronously after the request is accepted.
	//
	// example:
	//
	// SUBMITTED
	DispatchStatus *string `json:"dispatchStatus,omitempty" xml:"dispatchStatus,omitempty"`
	// The scan status. Valid values:
	//
	// - QUEUED: The scan is queued.
	//
	// - RUNNING: The scan is running.
	//
	// - SUCCESS: The scan is successful.
	//
	// - FAILED: The scan failed.
	//
	// - CANCELLED: The scan is canceled.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution ID of a scan. This ID is returned by the run operation or the execution record list.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
}

func (s CreateSessionScanTaskResponseBodyExecution) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanTaskResponseBodyExecution) GoString() string {
	return s.String()
}

func (s *CreateSessionScanTaskResponseBodyExecution) GetDispatchStatus() *string {
	return s.DispatchStatus
}

func (s *CreateSessionScanTaskResponseBodyExecution) GetStatus() *string {
	return s.Status
}

func (s *CreateSessionScanTaskResponseBodyExecution) GetTaskKey() *string {
	return s.TaskKey
}

func (s *CreateSessionScanTaskResponseBodyExecution) SetDispatchStatus(v string) *CreateSessionScanTaskResponseBodyExecution {
	s.DispatchStatus = &v
	return s
}

func (s *CreateSessionScanTaskResponseBodyExecution) SetStatus(v string) *CreateSessionScanTaskResponseBodyExecution {
	s.Status = &v
	return s
}

func (s *CreateSessionScanTaskResponseBodyExecution) SetTaskKey(v string) *CreateSessionScanTaskResponseBodyExecution {
	s.TaskKey = &v
	return s
}

func (s *CreateSessionScanTaskResponseBodyExecution) Validate() error {
	return dara.Validate(s)
}
