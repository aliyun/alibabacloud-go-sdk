// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iActivateQwenCreateApiRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ActivateQwenCreateApiRequest struct {
}

func (s ActivateQwenCreateApiRequest) String() string {
	return dara.Prettify(s)
}

func (s ActivateQwenCreateApiRequest) GoString() string {
	return s.String()
}

func (s *ActivateQwenCreateApiRequest) Validate() error {
	return dara.Validate(s)
}
