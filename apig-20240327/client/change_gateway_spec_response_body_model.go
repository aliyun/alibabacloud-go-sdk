// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeGatewaySpecResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ChangeGatewaySpecResponseBody
	GetCode() *string
	SetData(v *ChangeGatewaySpecResponseBodyData) *ChangeGatewaySpecResponseBody
	GetData() *ChangeGatewaySpecResponseBodyData
	SetMessage(v string) *ChangeGatewaySpecResponseBody
	GetMessage() *string
	SetRequestId(v string) *ChangeGatewaySpecResponseBody
	GetRequestId() *string
}

type ChangeGatewaySpecResponseBody struct {
	// Ok indicates that the transaction has been accepted. If the call fails, handle the error based on the HTTP status code and specific error code.
	//
	// example:
	//
	// Ok
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Returned when the order ID can be determined, and contains the string orderId. Omitted when the transaction is accepted but the order ID cannot be determined.
	//
	// example:
	//
	// {"orderId":"2000000000000001"}
	Data *ChangeGatewaySpecResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The specific cause returned when the call fails. This field is omitted in a successful response. The example shows the error description returned when the specified gateway does not exist.
	//
	// example:
	//
	// The specified gateway is not found.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The unique identifier for this API call. You can provide this ID when troubleshooting request issues.
	//
	// example:
	//
	// 6E3C4A29-B3D1-4D51-A35E-904B077F21BC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ChangeGatewaySpecResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewaySpecResponseBody) GoString() string {
	return s.String()
}

func (s *ChangeGatewaySpecResponseBody) GetCode() *string {
	return s.Code
}

func (s *ChangeGatewaySpecResponseBody) GetData() *ChangeGatewaySpecResponseBodyData {
	return s.Data
}

func (s *ChangeGatewaySpecResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ChangeGatewaySpecResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ChangeGatewaySpecResponseBody) SetCode(v string) *ChangeGatewaySpecResponseBody {
	s.Code = &v
	return s
}

func (s *ChangeGatewaySpecResponseBody) SetData(v *ChangeGatewaySpecResponseBodyData) *ChangeGatewaySpecResponseBody {
	s.Data = v
	return s
}

func (s *ChangeGatewaySpecResponseBody) SetMessage(v string) *ChangeGatewaySpecResponseBody {
	s.Message = &v
	return s
}

func (s *ChangeGatewaySpecResponseBody) SetRequestId(v string) *ChangeGatewaySpecResponseBody {
	s.RequestId = &v
	return s
}

func (s *ChangeGatewaySpecResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ChangeGatewaySpecResponseBodyData struct {
	// Optional. Returned when the transaction is accepted and the unique order ID can be determined. If omitted, you can query the order in the Order Center by gateway instance and submission time.
	//
	// example:
	//
	// 2000000000000001
	OrderId *string `json:"orderId,omitempty" xml:"orderId,omitempty"`
}

func (s ChangeGatewaySpecResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewaySpecResponseBodyData) GoString() string {
	return s.String()
}

func (s *ChangeGatewaySpecResponseBodyData) GetOrderId() *string {
	return s.OrderId
}

func (s *ChangeGatewaySpecResponseBodyData) SetOrderId(v string) *ChangeGatewaySpecResponseBodyData {
	s.OrderId = &v
	return s
}

func (s *ChangeGatewaySpecResponseBodyData) Validate() error {
	return dara.Validate(s)
}
