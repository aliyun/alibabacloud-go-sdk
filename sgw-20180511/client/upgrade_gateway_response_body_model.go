// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpgradeGatewayResponseBody
	GetCode() *string
	SetMessage(v string) *UpgradeGatewayResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpgradeGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpgradeGatewayResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *UpgradeGatewayResponseBody
	GetTaskId() *string
}

type UpgradeGatewayResponseBody struct {
	// The status code. The status code 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// CB300009-3850-4107-B291-59BDB4EDA183
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. Valid values:
	//
	// 	- true
	//
	// 	- false
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID.
	//
	// example:
	//
	// t-0001xv7je3580412***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s UpgradeGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpgradeGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *UpgradeGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpgradeGatewayResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpgradeGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpgradeGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpgradeGatewayResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *UpgradeGatewayResponseBody) SetCode(v string) *UpgradeGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *UpgradeGatewayResponseBody) SetMessage(v string) *UpgradeGatewayResponseBody {
	s.Message = &v
	return s
}

func (s *UpgradeGatewayResponseBody) SetRequestId(v string) *UpgradeGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpgradeGatewayResponseBody) SetSuccess(v bool) *UpgradeGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *UpgradeGatewayResponseBody) SetTaskId(v string) *UpgradeGatewayResponseBody {
	s.TaskId = &v
	return s
}

func (s *UpgradeGatewayResponseBody) Validate() error {
	return dara.Validate(s)
}
