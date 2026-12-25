// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenSgwServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v string) *OpenSgwServiceResponseBody
	GetOrderId() *string
	SetRequestId(v string) *OpenSgwServiceResponseBody
	GetRequestId() *string
}

type OpenSgwServiceResponseBody struct {
	// The order ID.
	//
	// example:
	//
	// 2410000000****
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// ECCBBC17-0C21-5272-9754-9C1AAF83****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OpenSgwServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OpenSgwServiceResponseBody) GoString() string {
	return s.String()
}

func (s *OpenSgwServiceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *OpenSgwServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OpenSgwServiceResponseBody) SetOrderId(v string) *OpenSgwServiceResponseBody {
	s.OrderId = &v
	return s
}

func (s *OpenSgwServiceResponseBody) SetRequestId(v string) *OpenSgwServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *OpenSgwServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
