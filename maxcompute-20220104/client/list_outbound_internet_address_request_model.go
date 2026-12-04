// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOutboundInternetAddressRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListOutboundInternetAddressRequest struct {
}

func (s ListOutboundInternetAddressRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOutboundInternetAddressRequest) GoString() string {
	return s.String()
}

func (s *ListOutboundInternetAddressRequest) Validate() error {
	return dara.Validate(s)
}
