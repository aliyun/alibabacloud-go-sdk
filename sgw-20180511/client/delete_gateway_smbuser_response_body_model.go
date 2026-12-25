// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewaySMBUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteGatewaySMBUserResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteGatewaySMBUserResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteGatewaySMBUserResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteGatewaySMBUserResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeleteGatewaySMBUserResponseBody
	GetTaskId() *string
}

type DeleteGatewaySMBUserResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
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
	// 89398CFB-4EB6-4C7E-BB3C-EF213AC8FA50
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-000c6hshwukkcfn3k**
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeleteGatewaySMBUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewaySMBUserResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteGatewaySMBUserResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteGatewaySMBUserResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteGatewaySMBUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteGatewaySMBUserResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteGatewaySMBUserResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeleteGatewaySMBUserResponseBody) SetCode(v string) *DeleteGatewaySMBUserResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteGatewaySMBUserResponseBody) SetMessage(v string) *DeleteGatewaySMBUserResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteGatewaySMBUserResponseBody) SetRequestId(v string) *DeleteGatewaySMBUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteGatewaySMBUserResponseBody) SetSuccess(v bool) *DeleteGatewaySMBUserResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteGatewaySMBUserResponseBody) SetTaskId(v string) *DeleteGatewaySMBUserResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeleteGatewaySMBUserResponseBody) Validate() error {
	return dara.Validate(s)
}
