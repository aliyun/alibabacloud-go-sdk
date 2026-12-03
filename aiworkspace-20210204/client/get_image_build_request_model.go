// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageBuildRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetImageBuildRequest struct {
}

func (s GetImageBuildRequest) String() string {
	return dara.Prettify(s)
}

func (s GetImageBuildRequest) GoString() string {
	return s.String()
}

func (s *GetImageBuildRequest) Validate() error {
	return dara.Validate(s)
}
