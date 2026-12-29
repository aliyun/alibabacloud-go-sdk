// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDiskPoolResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDiskPoolId(v string) *CreateDiskPoolResponseBody
	GetDiskPoolId() *string
	SetOrderId(v int64) *CreateDiskPoolResponseBody
	GetOrderId() *int64
	SetRequestId(v string) *CreateDiskPoolResponseBody
	GetRequestId() *string
}

type CreateDiskPoolResponseBody struct {
	// The ID of the disk pool instance.
	//
	// example:
	//
	// dp-xdsssafsda
	DiskPoolId *string `json:"DiskPoolId,omitempty" xml:"DiskPoolId,omitempty"`
	// The order ID.
	//
	// example:
	//
	// 50155660025****
	OrderId *int64 `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID. This parameter is returned regardless of whether the call is successful.
	//
	// example:
	//
	// 17EE62D8-064E-5404-8B0D-72122478****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateDiskPoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateDiskPoolResponseBody) GoString() string {
	return s.String()
}

func (s *CreateDiskPoolResponseBody) GetDiskPoolId() *string {
	return s.DiskPoolId
}

func (s *CreateDiskPoolResponseBody) GetOrderId() *int64 {
	return s.OrderId
}

func (s *CreateDiskPoolResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateDiskPoolResponseBody) SetDiskPoolId(v string) *CreateDiskPoolResponseBody {
	s.DiskPoolId = &v
	return s
}

func (s *CreateDiskPoolResponseBody) SetOrderId(v int64) *CreateDiskPoolResponseBody {
	s.OrderId = &v
	return s
}

func (s *CreateDiskPoolResponseBody) SetRequestId(v string) *CreateDiskPoolResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateDiskPoolResponseBody) Validate() error {
	return dara.Validate(s)
}
