// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunSessionScanTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RunSessionScanTaskResponseBody
	GetCode() *string
	SetDefinitionId(v string) *RunSessionScanTaskResponseBody
	GetDefinitionId() *string
	SetDispatchStatus(v string) *RunSessionScanTaskResponseBody
	GetDispatchStatus() *string
	SetMessage(v string) *RunSessionScanTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *RunSessionScanTaskResponseBody
	GetRequestId() *string
	SetStatus(v string) *RunSessionScanTaskResponseBody
	GetStatus() *string
	SetTaskKey(v string) *RunSessionScanTaskResponseBody
	GetTaskKey() *string
}

type RunSessionScanTaskResponseBody struct {
	// The business status code. A value of 200 indicates success. A backend error code, such as ERR.	- or InvalidParameter.*, indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The task definition ID, which is returned by the create or list task operation. The value must be a positive integer in string format.
	//
	// example:
	//
	// 1024
	DefinitionId *string `json:"definitionId,omitempty" xml:"definitionId,omitempty"`
	// The scheduling and delivery status. The status changes asynchronously after the request is accepted.
	//
	// example:
	//
	// SUBMITTED
	DispatchStatus *string `json:"dispatchStatus,omitempty" xml:"dispatchStatus,omitempty"`
	// The error description. This field is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The scan status. Valid values:
	//
	// - QUEUED: Queued.
	//
	// - RUNNING: Running.
	//
	// - SUCCESS: Successful.
	//
	// - FAILED: Failed.
	//
	// - CANCELLED: Canceled.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution ID of the scan, which is returned by the run operation or the execution record list.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
}

func (s RunSessionScanTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RunSessionScanTaskResponseBody) GoString() string {
	return s.String()
}

func (s *RunSessionScanTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *RunSessionScanTaskResponseBody) GetDefinitionId() *string {
	return s.DefinitionId
}

func (s *RunSessionScanTaskResponseBody) GetDispatchStatus() *string {
	return s.DispatchStatus
}

func (s *RunSessionScanTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RunSessionScanTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RunSessionScanTaskResponseBody) GetStatus() *string {
	return s.Status
}

func (s *RunSessionScanTaskResponseBody) GetTaskKey() *string {
	return s.TaskKey
}

func (s *RunSessionScanTaskResponseBody) SetCode(v string) *RunSessionScanTaskResponseBody {
	s.Code = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) SetDefinitionId(v string) *RunSessionScanTaskResponseBody {
	s.DefinitionId = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) SetDispatchStatus(v string) *RunSessionScanTaskResponseBody {
	s.DispatchStatus = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) SetMessage(v string) *RunSessionScanTaskResponseBody {
	s.Message = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) SetRequestId(v string) *RunSessionScanTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) SetStatus(v string) *RunSessionScanTaskResponseBody {
	s.Status = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) SetTaskKey(v string) *RunSessionScanTaskResponseBody {
	s.TaskKey = &v
	return s
}

func (s *RunSessionScanTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
