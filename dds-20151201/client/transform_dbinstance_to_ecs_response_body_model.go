// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTransformDBInstanceToEcsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v string) *TransformDBInstanceToEcsResponseBody
	GetOrderId() *string
	SetRequestId(v string) *TransformDBInstanceToEcsResponseBody
	GetRequestId() *string
}

type TransformDBInstanceToEcsResponseBody struct {
	// The ID of the order generated for the migration.
	//
	// example:
	//
	// 21010996721****
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 2F42BB4E-461F-5B55-A37C-53B1141C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s TransformDBInstanceToEcsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TransformDBInstanceToEcsResponseBody) GoString() string {
	return s.String()
}

func (s *TransformDBInstanceToEcsResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *TransformDBInstanceToEcsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TransformDBInstanceToEcsResponseBody) SetOrderId(v string) *TransformDBInstanceToEcsResponseBody {
	s.OrderId = &v
	return s
}

func (s *TransformDBInstanceToEcsResponseBody) SetRequestId(v string) *TransformDBInstanceToEcsResponseBody {
	s.RequestId = &v
	return s
}

func (s *TransformDBInstanceToEcsResponseBody) Validate() error {
	return dara.Validate(s)
}
