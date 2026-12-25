// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyGatewayResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ModifyGatewayResponseBody
	GetCode() *string
	SetGatewayId(v string) *ModifyGatewayResponseBody
	GetGatewayId() *string
	SetMessage(v string) *ModifyGatewayResponseBody
	GetMessage() *string
	SetRequestId(v string) *ModifyGatewayResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyGatewayResponseBody
	GetSuccess() *bool
}

type ModifyGatewayResponseBody struct {
	// The status code. A status code of 200 indicates that the request was successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The ID of the gateway.
	//
	// example:
	//
	// gw-0001xv7je3580031y***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The response message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 220E7407-DF77-428D-8955-B02CF8F82D07
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyGatewayResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyGatewayResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyGatewayResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifyGatewayResponseBody) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ModifyGatewayResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ModifyGatewayResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyGatewayResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyGatewayResponseBody) SetCode(v string) *ModifyGatewayResponseBody {
	s.Code = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetGatewayId(v string) *ModifyGatewayResponseBody {
	s.GatewayId = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetMessage(v string) *ModifyGatewayResponseBody {
	s.Message = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetRequestId(v string) *ModifyGatewayResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyGatewayResponseBody) SetSuccess(v bool) *ModifyGatewayResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyGatewayResponseBody) Validate() error {
	return dara.Validate(s)
}
