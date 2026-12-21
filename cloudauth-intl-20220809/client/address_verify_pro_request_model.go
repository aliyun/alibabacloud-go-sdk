// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddressVerifyProRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowedCountry(v string) *AddressVerifyProRequest
	GetAllowedCountry() *string
	SetDeviceToken(v string) *AddressVerifyProRequest
	GetDeviceToken() *string
	SetProductCode(v string) *AddressVerifyProRequest
	GetProductCode() *string
}

type AddressVerifyProRequest struct {
	// The list of allowed countries and regions. Only PHL (Philippines) is supported.
	//
	// example:
	//
	// PHL
	AllowedCountry *string `json:"AllowedCountry,omitempty" xml:"AllowedCountry,omitempty"`
	// The device token collected by the client SDK.
	//
	// example:
	//
	// Tk9SSUQuMS*****************ZDNmNWY5NzQxOW1o
	DeviceToken *string `json:"DeviceToken,omitempty" xml:"DeviceToken,omitempty"`
	// The product solution to be integrated. Valid values: ADD_VERIFY_PRO.
	//
	// example:
	//
	// ADD_VERIFY_PRO
	ProductCode *string `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
}

func (s AddressVerifyProRequest) String() string {
	return dara.Prettify(s)
}

func (s AddressVerifyProRequest) GoString() string {
	return s.String()
}

func (s *AddressVerifyProRequest) GetAllowedCountry() *string {
	return s.AllowedCountry
}

func (s *AddressVerifyProRequest) GetDeviceToken() *string {
	return s.DeviceToken
}

func (s *AddressVerifyProRequest) GetProductCode() *string {
	return s.ProductCode
}

func (s *AddressVerifyProRequest) SetAllowedCountry(v string) *AddressVerifyProRequest {
	s.AllowedCountry = &v
	return s
}

func (s *AddressVerifyProRequest) SetDeviceToken(v string) *AddressVerifyProRequest {
	s.DeviceToken = &v
	return s
}

func (s *AddressVerifyProRequest) SetProductCode(v string) *AddressVerifyProRequest {
	s.ProductCode = &v
	return s
}

func (s *AddressVerifyProRequest) Validate() error {
	return dara.Validate(s)
}
