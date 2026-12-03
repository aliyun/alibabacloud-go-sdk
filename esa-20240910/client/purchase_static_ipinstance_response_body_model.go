// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPurchaseStaticIPInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *PurchaseStaticIPInstanceResponseBody
	GetInstanceId() *string
	SetOrderId(v string) *PurchaseStaticIPInstanceResponseBody
	GetOrderId() *string
	SetRequestId(v string) *PurchaseStaticIPInstanceResponseBody
	GetRequestId() *string
}

type PurchaseStaticIPInstanceResponseBody struct {
	// The instance ID.
	//
	// example:
	//
	// esa-staticip-xxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The order ID.
	//
	// example:
	//
	// 31223****11
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 019FDF25-4DA4-5C4D-9BAF-A702F066CD87
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s PurchaseStaticIPInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PurchaseStaticIPInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *PurchaseStaticIPInstanceResponseBody) GetInstanceId() *string {
	return s.InstanceId
}

func (s *PurchaseStaticIPInstanceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *PurchaseStaticIPInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PurchaseStaticIPInstanceResponseBody) SetInstanceId(v string) *PurchaseStaticIPInstanceResponseBody {
	s.InstanceId = &v
	return s
}

func (s *PurchaseStaticIPInstanceResponseBody) SetOrderId(v string) *PurchaseStaticIPInstanceResponseBody {
	s.OrderId = &v
	return s
}

func (s *PurchaseStaticIPInstanceResponseBody) SetRequestId(v string) *PurchaseStaticIPInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *PurchaseStaticIPInstanceResponseBody) Validate() error {
	return dara.Validate(s)
}
