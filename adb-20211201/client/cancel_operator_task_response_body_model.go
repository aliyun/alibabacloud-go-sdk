// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelOperatorTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CancelOperatorTaskResponseBodyData) *CancelOperatorTaskResponseBody
	GetData() *CancelOperatorTaskResponseBodyData
	SetRequestId(v string) *CancelOperatorTaskResponseBody
	GetRequestId() *string
}

type CancelOperatorTaskResponseBody struct {
	// The returned data.
	//
	// example:
	//
	// {
	//
	//     "Success": true,
	//
	//     "TraceId": "tr_1f2e3d4c5b6a",
	//
	//     "TaskId": "op_4d5e6f708192a3b4c5d6e7f89f1c2b3a",
	//
	//     "Status": "RUNNING",
	//
	//     "Results": [
	//
	//       {"Id":"item_0","CancelResult":"CANCELLED"},
	//
	//       {"Id":"item_1","CancelResult":"TOO_LATE"},
	//
	//       {"Id":"item_2","CancelResult":"ALREADY_TERMINAL"}
	//
	//     ]
	//
	//   }
	Data *CancelOperatorTaskResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CancelOperatorTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelOperatorTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CancelOperatorTaskResponseBody) GetData() *CancelOperatorTaskResponseBodyData {
	return s.Data
}

func (s *CancelOperatorTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelOperatorTaskResponseBody) SetData(v *CancelOperatorTaskResponseBodyData) *CancelOperatorTaskResponseBody {
	s.Data = v
	return s
}

func (s *CancelOperatorTaskResponseBody) SetRequestId(v string) *CancelOperatorTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelOperatorTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CancelOperatorTaskResponseBodyData struct {
	// The error message.
	//
	// example:
	//
	// {"Code":"INVALID_ARGUMENT","Message":"unknown item_ids for task \"op_4d5e6f708192a3b4c5d6e7f89f1c2b3a\""}
	Error interface{} `json:"Error,omitempty" xml:"Error,omitempty"`
	// The list of cancellation results.
	//
	// example:
	//
	// [
	//
	//       {"Id":"item_0","CancelResult":"CANCELLED"},
	//
	//       {"Id":"item_1","CancelResult":"TOO_LATE"},
	//
	//       {"Id":"item_2","CancelResult":"ALREADY_TERMINAL"}
	//
	//     ]
	Results interface{} `json:"Results,omitempty" xml:"Results,omitempty"`
	// The recalculated aggregated status of the task after cancellation. Valid values: PENDING, RUNNING, SUCCEEDED, PARTIAL, FAILED, and CANCELLED. If there are still pending or running items, the value is RUNNING. If all items are canceled, the value is CANCELLED. If there is a mix of terminal states, the value is PARTIAL. It is returned only when the operation is successful.
	//
	// example:
	//
	// PARTIAL
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the business operation is successful. If the value is true, the cancellation results for individual items are returned. If the value is false, a business error envelope is returned. In this case, Data contains only Success, TraceId, and Error, and the HTTP status code remains 200. The failure to cancel a single item does not count as a business failure and is indicated by Results[].CancelResult.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task, in the format of op_ followed by a 32-character hexadecimal string, totaling 35 characters. It is returned only when the operation is successful.
	//
	// example:
	//
	// op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The backend Tracing Analysis ID, in the format of tr_ followed by a 12-character hexadecimal string. It is returned for both successful and failed business operations.
	//
	// example:
	//
	// tr_1a2b3c4d5e6f
	TraceId *string `json:"TraceId,omitempty" xml:"TraceId,omitempty"`
}

func (s CancelOperatorTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CancelOperatorTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *CancelOperatorTaskResponseBodyData) GetError() interface{} {
	return s.Error
}

func (s *CancelOperatorTaskResponseBodyData) GetResults() interface{} {
	return s.Results
}

func (s *CancelOperatorTaskResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *CancelOperatorTaskResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *CancelOperatorTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelOperatorTaskResponseBodyData) GetTraceId() *string {
	return s.TraceId
}

func (s *CancelOperatorTaskResponseBodyData) SetError(v interface{}) *CancelOperatorTaskResponseBodyData {
	s.Error = v
	return s
}

func (s *CancelOperatorTaskResponseBodyData) SetResults(v interface{}) *CancelOperatorTaskResponseBodyData {
	s.Results = v
	return s
}

func (s *CancelOperatorTaskResponseBodyData) SetStatus(v string) *CancelOperatorTaskResponseBodyData {
	s.Status = &v
	return s
}

func (s *CancelOperatorTaskResponseBodyData) SetSuccess(v bool) *CancelOperatorTaskResponseBodyData {
	s.Success = &v
	return s
}

func (s *CancelOperatorTaskResponseBodyData) SetTaskId(v string) *CancelOperatorTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *CancelOperatorTaskResponseBodyData) SetTraceId(v string) *CancelOperatorTaskResponseBodyData {
	s.TraceId = &v
	return s
}

func (s *CancelOperatorTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
