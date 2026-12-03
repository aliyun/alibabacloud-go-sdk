// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePeripheralDriverSwitchStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdatePeripheralDriverSwitchStatusResponseBody
	GetRequestId() *string
}

type UpdatePeripheralDriverSwitchStatusResponseBody struct {
	// The unique identifier of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdatePeripheralDriverSwitchStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdatePeripheralDriverSwitchStatusResponseBody) GoString() string {
	return s.String()
}

func (s *UpdatePeripheralDriverSwitchStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdatePeripheralDriverSwitchStatusResponseBody) SetRequestId(v string) *UpdatePeripheralDriverSwitchStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdatePeripheralDriverSwitchStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
