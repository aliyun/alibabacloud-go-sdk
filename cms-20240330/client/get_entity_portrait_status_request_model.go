// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEntityPortraitStatusRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetEntityPortraitStatusRequest struct {
}

func (s GetEntityPortraitStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEntityPortraitStatusRequest) GoString() string {
	return s.String()
}

func (s *GetEntityPortraitStatusRequest) Validate() error {
	return dara.Validate(s)
}
