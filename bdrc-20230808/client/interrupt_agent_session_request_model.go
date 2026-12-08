// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInterruptAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type InterruptAgentSessionRequest struct {
}

func (s InterruptAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s InterruptAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *InterruptAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
