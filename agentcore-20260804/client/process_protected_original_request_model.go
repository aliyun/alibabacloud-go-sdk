// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProcessProtectedOriginalRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ProcessProtectedOriginalRequest struct {
}

func (s ProcessProtectedOriginalRequest) String() string {
	return dara.Prettify(s)
}

func (s ProcessProtectedOriginalRequest) GoString() string {
	return s.String()
}

func (s *ProcessProtectedOriginalRequest) Validate() error {
	return dara.Validate(s)
}
