// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieAgentRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetLoopieAgentRequest struct {
}

func (s GetLoopieAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieAgentRequest) GoString() string {
	return s.String()
}

func (s *GetLoopieAgentRequest) Validate() error {
	return dara.Validate(s)
}
