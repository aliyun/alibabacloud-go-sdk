// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetChunkRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetChunkRequest struct {
}

func (s GetChunkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetChunkRequest) GoString() string {
	return s.String()
}

func (s *GetChunkRequest) Validate() error {
	return dara.Validate(s)
}
