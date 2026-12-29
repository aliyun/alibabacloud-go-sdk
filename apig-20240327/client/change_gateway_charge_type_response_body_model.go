// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeGatewayChargeTypeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ChangeGatewayChargeTypeResponseBody
	GetCode() *string
	SetMessage(v string) *ChangeGatewayChargeTypeResponseBody
	GetMessage() *string
	SetRequestId(v string) *ChangeGatewayChargeTypeResponseBody
	GetRequestId() *string
}

type ChangeGatewayChargeTypeResponseBody struct {
	// The response code. Ok is returned if the request is successful.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The response message, which describes the request processing result.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// DC7A7D5B-13A7-5D71-95B5-75C2F8C4B5E5
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ChangeGatewayChargeTypeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewayChargeTypeResponseBody) GoString() string {
	return s.String()
}

func (s *ChangeGatewayChargeTypeResponseBody) GetCode() *string {
	return s.Code
}

func (s *ChangeGatewayChargeTypeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ChangeGatewayChargeTypeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ChangeGatewayChargeTypeResponseBody) SetCode(v string) *ChangeGatewayChargeTypeResponseBody {
	s.Code = &v
	return s
}

func (s *ChangeGatewayChargeTypeResponseBody) SetMessage(v string) *ChangeGatewayChargeTypeResponseBody {
	s.Message = &v
	return s
}

func (s *ChangeGatewayChargeTypeResponseBody) SetRequestId(v string) *ChangeGatewayChargeTypeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ChangeGatewayChargeTypeResponseBody) Validate() error {
	return dara.Validate(s)
}
