// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPeripheralDriverSwitchStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDriverOwnerType(v string) *GetPeripheralDriverSwitchStatusRequest
	GetDriverOwnerType() *string
}

type GetPeripheralDriverSwitchStatusRequest struct {
	// The ownership type of the peripheral driver to query.
	//
	// This parameter is required.
	//
	// example:
	//
	// WUYING
	DriverOwnerType *string `json:"DriverOwnerType,omitempty" xml:"DriverOwnerType,omitempty"`
}

func (s GetPeripheralDriverSwitchStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPeripheralDriverSwitchStatusRequest) GoString() string {
	return s.String()
}

func (s *GetPeripheralDriverSwitchStatusRequest) GetDriverOwnerType() *string {
	return s.DriverOwnerType
}

func (s *GetPeripheralDriverSwitchStatusRequest) SetDriverOwnerType(v string) *GetPeripheralDriverSwitchStatusRequest {
	s.DriverOwnerType = &v
	return s
}

func (s *GetPeripheralDriverSwitchStatusRequest) Validate() error {
	return dara.Validate(s)
}
