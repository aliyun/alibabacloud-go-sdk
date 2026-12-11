// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPipelineDraftRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetPipelineDraftRequest struct {
}

func (s GetPipelineDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPipelineDraftRequest) GoString() string {
	return s.String()
}

func (s *GetPipelineDraftRequest) Validate() error {
	return dara.Validate(s)
}
