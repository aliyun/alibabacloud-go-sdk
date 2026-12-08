// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteAgentSessionRequest struct {
}

func (s DeleteAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *DeleteAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
