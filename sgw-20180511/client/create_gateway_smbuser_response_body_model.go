// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewaySMBUserResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateGatewaySMBUserResponseBody
	GetCode() *string
	SetMessage(v string) *CreateGatewaySMBUserResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateGatewaySMBUserResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateGatewaySMBUserResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *CreateGatewaySMBUserResponseBody
	GetTaskId() *string
}

type CreateGatewaySMBUserResponseBody struct {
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
	// 9083F167-95B1-4B40-B2CD-70DE068EC3**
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
	// t-000c6hshwukkbtxrb***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CreateGatewaySMBUserResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewaySMBUserResponseBody) GoString() string {
	return s.String()
}

func (s *CreateGatewaySMBUserResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateGatewaySMBUserResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateGatewaySMBUserResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateGatewaySMBUserResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateGatewaySMBUserResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateGatewaySMBUserResponseBody) SetCode(v string) *CreateGatewaySMBUserResponseBody {
	s.Code = &v
	return s
}

func (s *CreateGatewaySMBUserResponseBody) SetMessage(v string) *CreateGatewaySMBUserResponseBody {
	s.Message = &v
	return s
}

func (s *CreateGatewaySMBUserResponseBody) SetRequestId(v string) *CreateGatewaySMBUserResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateGatewaySMBUserResponseBody) SetSuccess(v bool) *CreateGatewaySMBUserResponseBody {
	s.Success = &v
	return s
}

func (s *CreateGatewaySMBUserResponseBody) SetTaskId(v string) *CreateGatewaySMBUserResponseBody {
	s.TaskId = &v
	return s
}

func (s *CreateGatewaySMBUserResponseBody) Validate() error {
	return dara.Validate(s)
}
