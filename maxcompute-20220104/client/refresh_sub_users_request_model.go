// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshSubUsersRequest interface {
	dara.Model
	String() string
	GoString() string
}

type RefreshSubUsersRequest struct {
}

func (s RefreshSubUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshSubUsersRequest) GoString() string {
	return s.String()
}

func (s *RefreshSubUsersRequest) Validate() error {
	return dara.Validate(s)
}
