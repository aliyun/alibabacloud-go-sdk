// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyFlussInstanceSpecResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v int64) *ModifyFlussInstanceSpecResponseBody
	GetOrderId() *int64
	SetRequestId(v string) *ModifyFlussInstanceSpecResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyFlussInstanceSpecResponseBody
	GetSuccess() *bool
}

type ModifyFlussInstanceSpecResponseBody struct {
	// The order ID.
	//
	// example:
	//
	// 211473228320700
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 67F33190-946B-1105-B6A1-E2DF0426DD51
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyFlussInstanceSpecResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyFlussInstanceSpecResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyFlussInstanceSpecResponseBody) GetOrderId() *int64 {
	return s.OrderId
}

func (s *ModifyFlussInstanceSpecResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyFlussInstanceSpecResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyFlussInstanceSpecResponseBody) SetOrderId(v int64) *ModifyFlussInstanceSpecResponseBody {
	s.OrderId = &v
	return s
}

func (s *ModifyFlussInstanceSpecResponseBody) SetRequestId(v string) *ModifyFlussInstanceSpecResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyFlussInstanceSpecResponseBody) SetSuccess(v bool) *ModifyFlussInstanceSpecResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyFlussInstanceSpecResponseBody) Validate() error {
	return dara.Validate(s)
}
