// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserBasicInfoRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetUserBasicInfoRequest struct {
}

func (s GetUserBasicInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserBasicInfoRequest) GoString() string {
	return s.String()
}

func (s *GetUserBasicInfoRequest) Validate() error {
	return dara.Validate(s)
}
