// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserInfoByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetUserInfoByProjectRequest struct {
}

func (s GetUserInfoByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserInfoByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetUserInfoByProjectRequest) Validate() error {
	return dara.Validate(s)
}
