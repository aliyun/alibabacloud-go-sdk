// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeletePipelineDraftRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeletePipelineDraftRequest struct {
}

func (s DeletePipelineDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s DeletePipelineDraftRequest) GoString() string {
	return s.String()
}

func (s *DeletePipelineDraftRequest) Validate() error {
	return dara.Validate(s)
}
