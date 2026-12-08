// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateModelOperatorServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOrderId(v string) *CreateModelOperatorServiceResponseBody
	GetOrderId() *string
	SetRequestId(v string) *CreateModelOperatorServiceResponseBody
	GetRequestId() *string
	SetServiceId(v string) *CreateModelOperatorServiceResponseBody
	GetServiceId() *string
}

type CreateModelOperatorServiceResponseBody struct {
	// The ID of the sales order generated when the model creation operator sub-service is created.
	//
	// example:
	//
	// 123456789012345
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The ID of the request. You can use the ID to locate and troubleshoot the request.
	//
	// example:
	//
	// ABB39CC3-4488-4857-905D-2E4A051D0521
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the model operator service that corresponds to the sales order. The return of this ID does not indicate that the service has been activated. You can call ListModelOperatorServices to query the subsequent status.
	//
	// example:
	//
	// adbpg-mo-123456789abc
	ServiceId *string `json:"ServiceId,omitempty" xml:"ServiceId,omitempty"`
}

func (s CreateModelOperatorServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateModelOperatorServiceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateModelOperatorServiceResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *CreateModelOperatorServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateModelOperatorServiceResponseBody) GetServiceId() *string {
	return s.ServiceId
}

func (s *CreateModelOperatorServiceResponseBody) SetOrderId(v string) *CreateModelOperatorServiceResponseBody {
	s.OrderId = &v
	return s
}

func (s *CreateModelOperatorServiceResponseBody) SetRequestId(v string) *CreateModelOperatorServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateModelOperatorServiceResponseBody) SetServiceId(v string) *CreateModelOperatorServiceResponseBody {
	s.ServiceId = &v
	return s
}

func (s *CreateModelOperatorServiceResponseBody) Validate() error {
	return dara.Validate(s)
}
