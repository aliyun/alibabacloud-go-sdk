// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetAgentSessionRequest struct {
}

func (s GetAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *GetAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
