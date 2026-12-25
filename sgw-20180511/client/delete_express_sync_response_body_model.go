// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteExpressSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteExpressSyncResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteExpressSyncResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteExpressSyncResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteExpressSyncResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteExpressSyncResponseBody
	GetTaskId() *string
}

type DeleteExpressSyncResponseBody struct {
	// The status code. A status code of 200 indicates a successful request.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A870C702-C3AC-4FC9-91E4-053D3E599A24
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0001xv7je357xv4st***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteExpressSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteExpressSyncResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteExpressSyncResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteExpressSyncResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteExpressSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteExpressSyncResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteExpressSyncResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteExpressSyncResponseBody) SetCode(v string) *DeleteExpressSyncResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteExpressSyncResponseBody) SetMessage(v string) *DeleteExpressSyncResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteExpressSyncResponseBody) SetRequestId(v string) *DeleteExpressSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteExpressSyncResponseBody) SetSuccess(v bool) *DeleteExpressSyncResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteExpressSyncResponseBody) SetTaskId(v string) *DeleteExpressSyncResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteExpressSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
