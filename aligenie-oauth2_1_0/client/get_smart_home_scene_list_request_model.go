// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSmartHomeSceneListRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetSmartHomeSceneListRequest struct {
}

func (s GetSmartHomeSceneListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSmartHomeSceneListRequest) GoString() string {
	return s.String()
}

func (s *GetSmartHomeSceneListRequest) Validate() error {
	return dara.Validate(s)
}
