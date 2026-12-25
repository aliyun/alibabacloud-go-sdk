// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadGatewayLogResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UploadGatewayLogResponseBody
	GetCode() *string
	SetMessage(v string) *UploadGatewayLogResponseBody
	GetMessage() *string
	SetRequestId(v string) *UploadGatewayLogResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UploadGatewayLogResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UploadGatewayLogResponseBody
	GetTaskId() *string
}

type UploadGatewayLogResponseBody struct {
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
	// The ID of the request.
	//
	// example:
	//
	// CB300009-3850-4107-B291-59BDB4EDA183
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// t-0001xv7je3580412f***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UploadGatewayLogResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UploadGatewayLogResponseBody) GoString() string {
	return s.String()
}

func (s *UploadGatewayLogResponseBody) GetCode() *string {
	return s.Code
}

func (s *UploadGatewayLogResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UploadGatewayLogResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UploadGatewayLogResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UploadGatewayLogResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UploadGatewayLogResponseBody) SetCode(v string) *UploadGatewayLogResponseBody {
	s.Code = &v
	return s
}

func (s *UploadGatewayLogResponseBody) SetMessage(v string) *UploadGatewayLogResponseBody {
	s.Message = &v
	return s
}

func (s *UploadGatewayLogResponseBody) SetRequestId(v string) *UploadGatewayLogResponseBody {
	s.RequestId = &v
	return s
}

func (s *UploadGatewayLogResponseBody) SetSuccess(v bool) *UploadGatewayLogResponseBody {
	s.Success = &v
	return s
}

func (s *UploadGatewayLogResponseBody) SetTaskId(v string) *UploadGatewayLogResponseBody {
	s.TaskId = &v
	return s
}

func (s *UploadGatewayLogResponseBody) Validate() error {
	return dara.Validate(s)
}
