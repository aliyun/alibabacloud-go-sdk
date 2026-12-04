// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOutboundInternetAddressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateOutboundInternetAddressRequest
	GetBody() *string
}

type UpdateOutboundInternetAddressRequest struct {
	// The JSON request body. The oldAddressList parameter specifies the list of addresses before the update, which can be obtained by calling ListOutboundInternetAddress. The newAddressList parameter specifies the list of addresses after the update. Addresses can include ports.
	//
	// example:
	//
	// {"oldAddressList":[],"newAddressList":["data.example.com:443"]}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateOutboundInternetAddressRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateOutboundInternetAddressRequest) GoString() string {
	return s.String()
}

func (s *UpdateOutboundInternetAddressRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateOutboundInternetAddressRequest) SetBody(v string) *UpdateOutboundInternetAddressRequest {
	s.Body = &v
	return s
}

func (s *UpdateOutboundInternetAddressRequest) Validate() error {
	return dara.Validate(s)
}
