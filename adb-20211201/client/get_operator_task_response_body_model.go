// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperatorTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetOperatorTaskResponseBodyData) *GetOperatorTaskResponseBody
	GetData() *GetOperatorTaskResponseBodyData
	SetRequestId(v string) *GetOperatorTaskResponseBody
	GetRequestId() *string
}

type GetOperatorTaskResponseBody struct {
	Data *GetOperatorTaskResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// 1AD222E9-E606-4A42-BF6D-8A4442913CEF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetOperatorTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetOperatorTaskResponseBody) GoString() string {
	return s.String()
}

func (s *GetOperatorTaskResponseBody) GetData() *GetOperatorTaskResponseBodyData {
	return s.Data
}

func (s *GetOperatorTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetOperatorTaskResponseBody) SetData(v *GetOperatorTaskResponseBodyData) *GetOperatorTaskResponseBody {
	s.Data = v
	return s
}

func (s *GetOperatorTaskResponseBody) SetRequestId(v string) *GetOperatorTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetOperatorTaskResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetOperatorTaskResponseBodyData struct {
	// example:
	//
	// 2026-12-22T11:15:00+08:00
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// example:
	//
	// {"Code":"INVALID_ARGUMENT","Message":"unknown item_ids for task \"op_4d5e6f708192a3b4c5d6e7f89f1c2b3a\""}
	Error interface{} `json:"Error,omitempty" xml:"Error,omitempty"`
	// example:
	//
	// [
	//
	//       {
	//
	//         "Id": "item_0", "Status": "SUCCEEDED", "PolicyOutcome": "ALLOW",
	//
	//         "Artifacts": [{"Kind":"image","Uri":"oss://bucket/mmkb-out/op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8/item_0.png","Format":"png","Sha256":"3b1f2c8d9e0a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f9012345678","SizeBytes":18432}],
	//
	//         "Data": {"width":150,"height":100,"format":"png"}, "ElapsedMs": 1200
	//
	//       },
	//
	//       {
	//
	//         "Id": "item_b", "Status": "SUCCEEDED", "PolicyOutcome": "ALLOW",
	//
	//         "Artifacts": [{"Kind":"image","Uri":"oss://bucket/mmkb-out/op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8/item_b.png","Format":"png","Sha256":"a1b2c3d4e5f60718293a4b5c6d7e8f903b1f2c8d9e0a4b5c6d7e8f9012345678","SizeBytes":16200}],
	//
	//         "Data": {"width":150,"height":90,"format":"png"}, "ElapsedMs": 1080
	//
	//       }
	//
	//     ]
	Items interface{} `json:"Items,omitempty" xml:"Items,omitempty"`
	// example:
	//
	// resize_image
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// example:
	//
	// {"Total":2,"Pending":0,"Running":0,"Succeeded":2,"Failed":0,"Cancelled":0,"Held":0}
	Summary interface{} `json:"Summary,omitempty" xml:"Summary,omitempty"`
	// example:
	//
	// op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// example:
	//
	// tr_1a2b3c4d5e6f
	TraceId *string `json:"TraceId,omitempty" xml:"TraceId,omitempty"`
	// example:
	//
	// 2026-12-22T11:15:03+08:00
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
	// example:
	//
	// {"ModelCalls":0,"PromptTokens":0,"CompletionTokens":0}
	Usage interface{} `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// example:
	//
	// v1
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetOperatorTaskResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetOperatorTaskResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetOperatorTaskResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetOperatorTaskResponseBodyData) GetError() interface{} {
	return s.Error
}

func (s *GetOperatorTaskResponseBodyData) GetItems() interface{} {
	return s.Items
}

func (s *GetOperatorTaskResponseBodyData) GetOperator() *string {
	return s.Operator
}

func (s *GetOperatorTaskResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetOperatorTaskResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *GetOperatorTaskResponseBodyData) GetSummary() interface{} {
	return s.Summary
}

func (s *GetOperatorTaskResponseBodyData) GetTaskId() *string {
	return s.TaskId
}

func (s *GetOperatorTaskResponseBodyData) GetTraceId() *string {
	return s.TraceId
}

func (s *GetOperatorTaskResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetOperatorTaskResponseBodyData) GetUsage() interface{} {
	return s.Usage
}

func (s *GetOperatorTaskResponseBodyData) GetVersion() *string {
	return s.Version
}

func (s *GetOperatorTaskResponseBodyData) SetCreatedAt(v string) *GetOperatorTaskResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetError(v interface{}) *GetOperatorTaskResponseBodyData {
	s.Error = v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetItems(v interface{}) *GetOperatorTaskResponseBodyData {
	s.Items = v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetOperator(v string) *GetOperatorTaskResponseBodyData {
	s.Operator = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetStatus(v string) *GetOperatorTaskResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetSuccess(v bool) *GetOperatorTaskResponseBodyData {
	s.Success = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetSummary(v interface{}) *GetOperatorTaskResponseBodyData {
	s.Summary = v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetTaskId(v string) *GetOperatorTaskResponseBodyData {
	s.TaskId = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetTraceId(v string) *GetOperatorTaskResponseBodyData {
	s.TraceId = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetUpdatedAt(v string) *GetOperatorTaskResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetUsage(v interface{}) *GetOperatorTaskResponseBodyData {
	s.Usage = v
	return s
}

func (s *GetOperatorTaskResponseBodyData) SetVersion(v string) *GetOperatorTaskResponseBodyData {
	s.Version = &v
	return s
}

func (s *GetOperatorTaskResponseBodyData) Validate() error {
	return dara.Validate(s)
}
