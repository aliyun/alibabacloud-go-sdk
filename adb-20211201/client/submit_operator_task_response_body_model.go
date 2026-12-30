// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitOperatorTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *SubmitOperatorTaskResponseBodyData) *SubmitOperatorTaskResponseBody
	GetData() *SubmitOperatorTaskResponseBodyData
	SetRequestId(v string) *SubmitOperatorTaskResponseBody
	GetRequestId() *string
}

type SubmitOperatorTaskResponseBody struct {
	// The response data.
	//
	// example:
	//
	// {
	//
	//     "Success": true,
	//
	//     "TraceId": "tr_1a2b3c4d5e6f",
	//
	//     "TaskId": "op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8",
	//
	//     "Operator": "resize_image",
	//
	//     "Version": "v1",
	//
	//     "Status": "PENDING",
	//
	//     "Summary": {"Total":2,"Pending":2,"Running":0,"Succeeded":0,"Failed":0,"Cancelled":0,"Held":0},
	//
	//     "Items": [{"Id":"item_0","Status":"PENDING"},{"Id":"item_b","Status":"PENDING"}],
	//
	//     "Usage": {"ModelCalls":0,"PromptTokens":0,"CompletionTokens":0},
	//
	//     "CreatedAt": "2026-12-24T11:15:00+08:00",
	//
	//     "UpdatedAt": "2026-12-24T11:15:00+08:00"
	//
	//   }
	Data *SubmitOperatorTaskResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitOperatorTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitOperatorTaskResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitOperatorTaskResponseBody) GetData() *SubmitOperatorTaskResponseBodyData {
	return s.Data
}

func (s *SubmitOperatorTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitOperatorTaskResponseBody) SetData(v *SubmitOperatorTaskResponseBodyData) *SubmitOperatorTaskResponseBody {
	s.Data = v
	return s
}

func (s *SubmitOperatorTaskResponseBody) SetRequestId(v string) *SubmitOperatorTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitOperatorTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitOperatorTaskResponseBodyData struct {
	// The time when the task was created. The time is in ISO 8601 format with second precision and in the UTC+8 time zone. It is returned only when the operation is successful.
	//
	// example:
	//
	// 2026-12-22T11:15:00+08:00
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The error message.
	//
	// example:
	//
	// {
	//
	//       "Code": "OPERATOR_DISABLED",
	//
	//       "Message": "operator \"render_sensitive_image@v1\" is not enabled on the current cluster version",
	//
	//       "Retryable": false
	//
	//     }
	Error interface{} `json:"Error,omitempty" xml:"Error,omitempty"`
	// The list data.
	//
	// example:
	//
	// [{"Id":"item_0","Status":"PENDING"},{"Id":"item_b","Status":"PENDING"}]
	Items interface{} `json:"Items,omitempty" xml:"Items,omitempty"`
	// The name of the operator accepted for the task. It is returned only when the operation is successful.
	//
	// example:
	//
	// resize_image
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The aggregated status of the task. PENDING indicates that all items are waiting to be processed. RUNNING indicates that there are still items waiting to be processed or running. SUCCEEDED, FAILED, and CANCELLED indicate that all items are successful, failed, and canceled, respectively. PARTIAL indicates other mixed terminal states. The terminal states are SUCCEEDED, PARTIAL, FAILED, and CANCELLED. The acceptance response is usually PENDING.
	//
	// example:
	//
	// PENDING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// Indicates whether the business operation is successful. If the value is true, the task snapshot is returned. If the value is false, a business error envelope is returned, and Data only contains Success, TraceId, and Error. The HTTP status code remains 200.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The summary.
	//
	// example:
	//
	// {"Total":2,"Pending":2,"Running":0,"Succeeded":0,"Failed":0,"Cancelled":0,"Held":0}
	Summary interface{} `json:"Summary,omitempty" xml:"Summary,omitempty"`
	// The task ID. The format is an opaque random value of op_ followed by 32 hexadecimal characters (35 characters in total). This ID is used for subsequent progress queries and cancellations. It is returned only when the operation is successful.
	//
	// example:
	//
	// op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The backend Tracing Analysis ID. The format is tr_ followed by 12 hexadecimal characters. It is returned for both successful and failed business operations.
	//
	// example:
	//
	// tr_1a2b3c4d5e6f
	TraceId *string `json:"TraceId,omitempty" xml:"TraceId,omitempty"`
	// The time when the task was last updated. The value is the maximum update time of the task and all items. The time is in ISO 8601 format with second precision and in the UTC+8 time zone. It is returned only when the operation is successful.
	//
	// example:
	//
	// 2026-12-22T11:15:00+08:00
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// The usage statistics.
	//
	// example:
	//
	// {"ModelCalls":0,"PromptTokens":0,"CompletionTokens":0}
	Usage interface{} `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// The version of the operator accepted for the task. It is returned only when the operation is successful.
	//
	// example:
	//
	// v1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s SubmitOperatorTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SubmitOperatorTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *SubmitOperatorTaskResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *SubmitOperatorTaskResponseBodyData) GetError() interface{} {
	return s.Error
}

func (s *SubmitOperatorTaskResponseBodyData) GetItems() interface{} {
	return s.Items
}

func (s *SubmitOperatorTaskResponseBodyData) GetOperator() *string {
	return s.Operator
}

func (s *SubmitOperatorTaskResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *SubmitOperatorTaskResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *SubmitOperatorTaskResponseBodyData) GetSummary() interface{} {
	return s.Summary
}

func (s *SubmitOperatorTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *SubmitOperatorTaskResponseBodyData) GetTraceId() *string {
	return s.TraceId
}

func (s *SubmitOperatorTaskResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *SubmitOperatorTaskResponseBodyData) GetUsage() interface{} {
	return s.Usage
}

func (s *SubmitOperatorTaskResponseBodyData) GetVersion() *string {
	return s.Version
}

func (s *SubmitOperatorTaskResponseBodyData) SetCreatedAt(v string) *SubmitOperatorTaskResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetError(v interface{}) *SubmitOperatorTaskResponseBodyData {
	s.Error = v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetItems(v interface{}) *SubmitOperatorTaskResponseBodyData {
	s.Items = v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetOperator(v string) *SubmitOperatorTaskResponseBodyData {
	s.Operator = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetStatus(v string) *SubmitOperatorTaskResponseBodyData {
	s.Status = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetSuccess(v bool) *SubmitOperatorTaskResponseBodyData {
	s.Success = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetSummary(v interface{}) *SubmitOperatorTaskResponseBodyData {
	s.Summary = v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetTaskId(v string) *SubmitOperatorTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetTraceId(v string) *SubmitOperatorTaskResponseBodyData {
	s.TraceId = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetUpdatedAt(v string) *SubmitOperatorTaskResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetUsage(v interface{}) *SubmitOperatorTaskResponseBodyData {
	s.Usage = v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) SetVersion(v string) *SubmitOperatorTaskResponseBodyData {
	s.Version = &v
	return s
}

func (s *SubmitOperatorTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
