// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPeripheralDriverSwitchStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetPeripheralDriverSwitchStatusResponseBody
	GetRequestId() *string
	SetStatus(v string) *GetPeripheralDriverSwitchStatusResponseBody
	GetStatus() *string
}

type GetPeripheralDriverSwitchStatusResponseBody struct {
	// The unique identifier of the API request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The peripheral driver switch status for the queried owner type.
	//
	// example:
	//
	// ENABLED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetPeripheralDriverSwitchStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPeripheralDriverSwitchStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetPeripheralDriverSwitchStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPeripheralDriverSwitchStatusResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetPeripheralDriverSwitchStatusResponseBody) SetRequestId(v string) *GetPeripheralDriverSwitchStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPeripheralDriverSwitchStatusResponseBody) SetStatus(v string) *GetPeripheralDriverSwitchStatusResponseBody {
	s.Status = &v
	return s
}

func (s *GetPeripheralDriverSwitchStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
