// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayClassResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBuyURL(v string) *ModifyGatewayClassResponseBody
	GetBuyURL() *string
	SetCode(v string) *ModifyGatewayClassResponseBody
	GetCode() *string
	SetMessage(v string) *ModifyGatewayClassResponseBody
	GetMessage() *string
	SetRequestId(v string) *ModifyGatewayClassResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyGatewayClassResponseBody
	GetSuccess() *bool
	SetTaskId(v string) *ModifyGatewayClassResponseBody
	GetTaskId() *string
}

type ModifyGatewayClassResponseBody struct {
	// The purchase link for upgrading a subscription gateway.
	//
	// example:
	//
	// https://common-buy.aliyun.com/?commodityCode=hcs_sgw_csg_pre&orderType=UPGRADE&instanceId=gw-000c6hshwukjwc7e1***#/upgrade
	BuyURL *string `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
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
	// 395B1136-982E-4F95-BDCE-7323FFEF499E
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
	// t-0001xv7je3580bx6v***
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s ModifyGatewayClassResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayClassResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyGatewayClassResponseBody) GetBuyURL() *string {
	return s.BuyURL
}

func (s *ModifyGatewayClassResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifyGatewayClassResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ModifyGatewayClassResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyGatewayClassResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyGatewayClassResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ModifyGatewayClassResponseBody) SetBuyURL(v string) *ModifyGatewayClassResponseBody {
	s.BuyURL = &v
	return s
}

func (s *ModifyGatewayClassResponseBody) SetCode(v string) *ModifyGatewayClassResponseBody {
	s.Code = &v
	return s
}

func (s *ModifyGatewayClassResponseBody) SetMessage(v string) *ModifyGatewayClassResponseBody {
	s.Message = &v
	return s
}

func (s *ModifyGatewayClassResponseBody) SetRequestId(v string) *ModifyGatewayClassResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyGatewayClassResponseBody) SetSuccess(v bool) *ModifyGatewayClassResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyGatewayClassResponseBody) SetTaskId(v string) *ModifyGatewayClassResponseBody {
	s.TaskId = &v
	return s
}

func (s *ModifyGatewayClassResponseBody) Validate() error {
	return dara.Validate(s)
}
