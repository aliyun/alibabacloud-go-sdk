// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreatePoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v string) *CreatePoolResponseBody
	GetOrderId() *string
	SetPoolId(v string) *CreatePoolResponseBody
	GetPoolId() *string
	SetRequestId(v string) *CreatePoolResponseBody
	GetRequestId() *string
}

type CreatePoolResponseBody struct {
	// The order ID in the Lingxiao sales domain. Production and deployment progress is subject to asynchronous processes. You can call GetPool to query the pool status.
	//
	// example:
	//
	// 2026110400012345678
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The ID of the created pool, in the g3p-xxxxxx format.
	//
	// example:
	//
	// kvcs-pool-xxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// request-id-xxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreatePoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreatePoolResponseBody) GoString() string {
	return s.String()
}

func (s *CreatePoolResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *CreatePoolResponseBody) GetPoolId() *string {
	return s.PoolId
}

func (s *CreatePoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreatePoolResponseBody) SetOrderId(v string) *CreatePoolResponseBody {
	s.OrderId = &v
	return s
}

func (s *CreatePoolResponseBody) SetPoolId(v string) *CreatePoolResponseBody {
	s.PoolId = &v
	return s
}

func (s *CreatePoolResponseBody) SetRequestId(v string) *CreatePoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreatePoolResponseBody) Validate() error {
	return dara.Validate(s)
}
