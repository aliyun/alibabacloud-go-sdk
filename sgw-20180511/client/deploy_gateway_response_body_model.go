// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeployGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeployGatewayResponseBody
	GetCode() *string
	SetMessage(v string) *DeployGatewayResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeployGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeployGatewayResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *DeployGatewayResponseBody
	GetTaskId() *string
}

type DeployGatewayResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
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
	// 8FEAFE9D-66C2-46AB-833B-35269EC7524C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// t-0001xv7je35800307***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s DeployGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeployGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *DeployGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeployGatewayResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeployGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeployGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeployGatewayResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *DeployGatewayResponseBody) SetCode(v string) *DeployGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *DeployGatewayResponseBody) SetMessage(v string) *DeployGatewayResponseBody {
	s.Message = &v
	return s
}

func (s *DeployGatewayResponseBody) SetRequestId(v string) *DeployGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeployGatewayResponseBody) SetSuccess(v bool) *DeployGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *DeployGatewayResponseBody) SetTaskId(v string) *DeployGatewayResponseBody {
	s.TaskId = &v
	return s
}

func (s *DeployGatewayResponseBody) Validate() error {
	return dara.Validate(s)
}
