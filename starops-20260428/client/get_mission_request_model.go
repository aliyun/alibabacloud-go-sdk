// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMissionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetMissionRequest struct {
}

func (s GetMissionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMissionRequest) GoString() string {
	return s.String()
}

func (s *GetMissionRequest) Validate() error {
	return dara.Validate(s)
}
