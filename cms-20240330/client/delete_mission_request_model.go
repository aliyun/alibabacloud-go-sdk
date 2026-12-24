// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMissionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteMissionRequest struct {
}

func (s DeleteMissionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMissionRequest) GoString() string {
	return s.String()
}

func (s *DeleteMissionRequest) Validate() error {
	return dara.Validate(s)
}
