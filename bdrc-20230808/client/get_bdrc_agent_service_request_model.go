// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBdrcAgentServiceRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetBdrcAgentServiceRequest struct {
}

func (s GetBdrcAgentServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetBdrcAgentServiceRequest) GoString() string {
	return s.String()
}

func (s *GetBdrcAgentServiceRequest) Validate() error {
	return dara.Validate(s)
}
