// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenBdrcAgentServiceRequest interface {
	dara.Model
	String() string
	GoString() string
}

type OpenBdrcAgentServiceRequest struct {
}

func (s OpenBdrcAgentServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s OpenBdrcAgentServiceRequest) GoString() string {
	return s.String()
}

func (s *OpenBdrcAgentServiceRequest) Validate() error {
	return dara.Validate(s)
}
