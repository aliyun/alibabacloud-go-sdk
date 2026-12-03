// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePeripheralDriverSwitchStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDriverOwnerType(v string) *UpdatePeripheralDriverSwitchStatusRequest
	GetDriverOwnerType() *string
	SetStatus(v string) *UpdatePeripheralDriverSwitchStatusRequest
	GetStatus() *string
}

type UpdatePeripheralDriverSwitchStatusRequest struct {
	// The driver ownership type for which to set the peripheral driver enabling status.
	//
	// This parameter is required.
	//
	// example:
	//
	// WUYING
	DriverOwnerType *string `json:"DriverOwnerType,omitempty" xml:"DriverOwnerType,omitempty"`
	// The enabling status of the peripheral driver. Valid values:
	//
	// - ENABLED: Enabled.
	//
	// - DISABLED: Disabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// ENABLED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s UpdatePeripheralDriverSwitchStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePeripheralDriverSwitchStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdatePeripheralDriverSwitchStatusRequest) GetDriverOwnerType() *string {
	return s.DriverOwnerType
}

func (s *UpdatePeripheralDriverSwitchStatusRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdatePeripheralDriverSwitchStatusRequest) SetDriverOwnerType(v string) *UpdatePeripheralDriverSwitchStatusRequest {
	s.DriverOwnerType = &v
	return s
}

func (s *UpdatePeripheralDriverSwitchStatusRequest) SetStatus(v string) *UpdatePeripheralDriverSwitchStatusRequest {
	s.Status = &v
	return s
}

func (s *UpdatePeripheralDriverSwitchStatusRequest) Validate() error {
	return dara.Validate(s)
}
