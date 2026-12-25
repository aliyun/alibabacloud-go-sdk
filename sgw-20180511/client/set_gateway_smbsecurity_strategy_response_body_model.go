// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetGatewaySMBSecurityStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetGatewaySMBSecurityStrategyResponseBody
	GetCode() *string
	SetMessage(v string) *SetGatewaySMBSecurityStrategyResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetGatewaySMBSecurityStrategyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SetGatewaySMBSecurityStrategyResponseBody
	GetSuccess() *bool
}

type SetGatewaySMBSecurityStrategyResponseBody struct {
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
	// 735B642E-6564-4A87-99A0-3609F67C787E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	//
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SetGatewaySMBSecurityStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetGatewaySMBSecurityStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) SetCode(v string) *SetGatewaySMBSecurityStrategyResponseBody {
	s.Code = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) SetMessage(v string) *SetGatewaySMBSecurityStrategyResponseBody {
	s.Message = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) SetRequestId(v string) *SetGatewaySMBSecurityStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) SetSuccess(v bool) *SetGatewaySMBSecurityStrategyResponseBody {
	s.Success = &v
	return s
}

func (s *SetGatewaySMBSecurityStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
