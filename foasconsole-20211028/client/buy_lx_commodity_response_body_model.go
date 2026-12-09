// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBuyLxCommodityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v int64) *BuyLxCommodityResponseBody
	GetOrderId() *int64
	SetRequestId(v string) *BuyLxCommodityResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *BuyLxCommodityResponseBody
	GetSuccess() *bool
}

type BuyLxCommodityResponseBody struct {
	// The order ID.
	//
	// example:
	//
	// 1234567890123456
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s BuyLxCommodityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BuyLxCommodityResponseBody) GoString() string {
	return s.String()
}

func (s *BuyLxCommodityResponseBody) GetOrderId() *int64 {
	return s.OrderId
}

func (s *BuyLxCommodityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BuyLxCommodityResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *BuyLxCommodityResponseBody) SetOrderId(v int64) *BuyLxCommodityResponseBody {
	s.OrderId = &v
	return s
}

func (s *BuyLxCommodityResponseBody) SetRequestId(v string) *BuyLxCommodityResponseBody {
	s.RequestId = &v
	return s
}

func (s *BuyLxCommodityResponseBody) SetSuccess(v bool) *BuyLxCommodityResponseBody {
	s.Success = &v
	return s
}

func (s *BuyLxCommodityResponseBody) Validate() error {
	return dara.Validate(s)
}
