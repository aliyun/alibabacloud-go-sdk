// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSceneListRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetSceneListRequest struct {
}

func (s GetSceneListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSceneListRequest) GoString() string {
	return s.String()
}

func (s *GetSceneListRequest) Validate() error {
	return dara.Validate(s)
}
