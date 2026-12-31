// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClearKgDataResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ClearKgDataResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ClearKgDataResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ClearKgDataResponseBody
	GetMessage() *string
	SetRequestId(v string) *ClearKgDataResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ClearKgDataResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *ClearKgDataResponseBody
	GetTaskId() *string
}

type ClearKgDataResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The backend exception details.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t01
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ClearKgDataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ClearKgDataResponseBody) GoString() string {
	return s.String()
}

func (s *ClearKgDataResponseBody) GetCode() *string {
	return s.Code
}

func (s *ClearKgDataResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ClearKgDataResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ClearKgDataResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ClearKgDataResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ClearKgDataResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ClearKgDataResponseBody) SetCode(v string) *ClearKgDataResponseBody {
	s.Code = &v
	return s
}

func (s *ClearKgDataResponseBody) SetHttpStatusCode(v int32) *ClearKgDataResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ClearKgDataResponseBody) SetMessage(v string) *ClearKgDataResponseBody {
	s.Message = &v
	return s
}

func (s *ClearKgDataResponseBody) SetRequestId(v string) *ClearKgDataResponseBody {
	s.RequestId = &v
	return s
}

func (s *ClearKgDataResponseBody) SetSuccess(v bool) *ClearKgDataResponseBody {
	s.Success = &v
	return s
}

func (s *ClearKgDataResponseBody) SetTaskId(v string) *ClearKgDataResponseBody {
	s.TaskId = &v
	return s
}

func (s *ClearKgDataResponseBody) Validate() error {
	return dara.Validate(s)
}
