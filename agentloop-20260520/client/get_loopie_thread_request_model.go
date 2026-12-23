// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLoopieThreadRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetLoopieThreadRequest struct {
}

func (s GetLoopieThreadRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLoopieThreadRequest) GoString() string {
	return s.String()
}

func (s *GetLoopieThreadRequest) Validate() error {
	return dara.Validate(s)
}
