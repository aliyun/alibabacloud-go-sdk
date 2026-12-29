// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDiskPoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v int64) *UpdateDiskPoolResponseBody
	GetOrderId() *int64
	SetRequestId(v string) *UpdateDiskPoolResponseBody
	GetRequestId() *string
}

type UpdateDiskPoolResponseBody struct {
	// The order ID.
	//
	// example:
	//
	// 50155660025****
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID. A request ID is returned regardless of whether the API call is successful.
	//
	// example:
	//
	// C123F94F-4E38-19AE-942A-A8D6F44F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateDiskPoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateDiskPoolResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateDiskPoolResponseBody) GetOrderId() *int64 {
	return s.OrderId
}

func (s *UpdateDiskPoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateDiskPoolResponseBody) SetOrderId(v int64) *UpdateDiskPoolResponseBody {
	s.OrderId = &v
	return s
}

func (s *UpdateDiskPoolResponseBody) SetRequestId(v string) *UpdateDiskPoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateDiskPoolResponseBody) Validate() error {
	return dara.Validate(s)
}
