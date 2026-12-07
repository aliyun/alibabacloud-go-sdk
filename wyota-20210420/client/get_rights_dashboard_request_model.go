// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRightsDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetRightsDashboardRequest struct {
}

func (s GetRightsDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s GetRightsDashboardRequest) GoString() string {
	return s.String()
}

func (s *GetRightsDashboardRequest) Validate() error {
	return dara.Validate(s)
}
