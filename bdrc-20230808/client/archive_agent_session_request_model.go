// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iArchiveAgentSessionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ArchiveAgentSessionRequest struct {
}

func (s ArchiveAgentSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s ArchiveAgentSessionRequest) GoString() string {
	return s.String()
}

func (s *ArchiveAgentSessionRequest) Validate() error {
	return dara.Validate(s)
}
