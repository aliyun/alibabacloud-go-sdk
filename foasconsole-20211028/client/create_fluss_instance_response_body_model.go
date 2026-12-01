// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFlussInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderInfo(v *CreateFlussInstanceResponseBodyOrderInfo) *CreateFlussInstanceResponseBody
	GetOrderInfo() *CreateFlussInstanceResponseBodyOrderInfo
	SetRequestId(v string) *CreateFlussInstanceResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateFlussInstanceResponseBody
	GetSuccess() *bool
}

type CreateFlussInstanceResponseBody struct {
	// The order information returned after the instance is created, including the order ID and the instance ID.
	OrderInfo *CreateFlussInstanceResponseBodyOrderInfo `json:"OrderInfo,omitempty" xml:"OrderInfo,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 67F33190-946B-1105-B6A1-E2DF0426DD51
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateFlussInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateFlussInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateFlussInstanceResponseBody) GetOrderInfo() *CreateFlussInstanceResponseBodyOrderInfo {
	return s.OrderInfo
}

func (s *CreateFlussInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateFlussInstanceResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateFlussInstanceResponseBody) SetOrderInfo(v *CreateFlussInstanceResponseBodyOrderInfo) *CreateFlussInstanceResponseBody {
	s.OrderInfo = v
	return s
}

func (s *CreateFlussInstanceResponseBody) SetRequestId(v string) *CreateFlussInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateFlussInstanceResponseBody) SetSuccess(v bool) *CreateFlussInstanceResponseBody {
	s.Success = &v
	return s
}

func (s *CreateFlussInstanceResponseBody) Validate() error {
	if s.OrderInfo != nil {
		if err := s.OrderInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateFlussInstanceResponseBodyOrderInfo struct {
	// The instance ID.
	//
	// example:
	//
	// fluss-cn-xxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The order ID.
	//
	// example:
	//
	// 210406354694567
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
}

func (s CreateFlussInstanceResponseBodyOrderInfo) String() string {
	return dara.Prettify(s)
}

func (s CreateFlussInstanceResponseBodyOrderInfo) GoString() string {
	return s.String()
}

func (s *CreateFlussInstanceResponseBodyOrderInfo) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateFlussInstanceResponseBodyOrderInfo) GetOrderId() *int64 {
	return s.OrderId
}

func (s *CreateFlussInstanceResponseBodyOrderInfo) SetInstanceId(v string) *CreateFlussInstanceResponseBodyOrderInfo {
	s.InstanceId = &v
	return s
}

func (s *CreateFlussInstanceResponseBodyOrderInfo) SetOrderId(v int64) *CreateFlussInstanceResponseBodyOrderInfo {
	s.OrderId = &v
	return s
}

func (s *CreateFlussInstanceResponseBodyOrderInfo) Validate() error {
	return dara.Validate(s)
}
