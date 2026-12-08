// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWatermarkSignTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateWatermarkSignTaskResponseBody
	GetCode() *string
	SetHttpStatusCode(v string) *CreateWatermarkSignTaskResponseBody
	GetHttpStatusCode() *string
	SetMessage(v string) *CreateWatermarkSignTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateWatermarkSignTaskResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateWatermarkSignTaskResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CreateWatermarkSignTaskResponseBody
	GetTaskId() *string
}

type CreateWatermarkSignTaskResponseBody struct {
	// The status code. A value of 200 indicates success.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code. If the request is successful, `200` is returned.
	//
	// example:
	//
	// 200
	HttpStatusCode *string `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The details of the backend exception.
	//
	// example:
	//
	// poll timeout: no result within 30m0s
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the combined task. You can use this ID to query the task result by calling GetWatermarkSignTaskResult.
	//
	// example:
	//
	// f47ac10b-58cc-4372-a567-0e02b2c3d479
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateWatermarkSignTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWatermarkSignTaskResponseBody) GoString() string {
	return s.String()
}

func (s *CreateWatermarkSignTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateWatermarkSignTaskResponseBody) GetHttpStatusCode() *string {
	return s.HttpStatusCode
}

func (s *CreateWatermarkSignTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateWatermarkSignTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateWatermarkSignTaskResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateWatermarkSignTaskResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateWatermarkSignTaskResponseBody) SetCode(v string) *CreateWatermarkSignTaskResponseBody {
	s.Code = &v
	return s
}

func (s *CreateWatermarkSignTaskResponseBody) SetHttpStatusCode(v string) *CreateWatermarkSignTaskResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateWatermarkSignTaskResponseBody) SetMessage(v string) *CreateWatermarkSignTaskResponseBody {
	s.Message = &v
	return s
}

func (s *CreateWatermarkSignTaskResponseBody) SetRequestId(v string) *CreateWatermarkSignTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateWatermarkSignTaskResponseBody) SetSuccess(v bool) *CreateWatermarkSignTaskResponseBody {
	s.Success = &v
	return s
}

func (s *CreateWatermarkSignTaskResponseBody) SetTaskId(v string) *CreateWatermarkSignTaskResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateWatermarkSignTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
