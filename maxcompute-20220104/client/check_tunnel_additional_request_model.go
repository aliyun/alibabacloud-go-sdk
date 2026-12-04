// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckTunnelAdditionalRequest interface {
	dara.Model
	String() string
	GoString() string
}

type CheckTunnelAdditionalRequest struct {
}

func (s CheckTunnelAdditionalRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckTunnelAdditionalRequest) GoString() string {
	return s.String()
}

func (s *CheckTunnelAdditionalRequest) Validate() error {
	return dara.Validate(s)
}
