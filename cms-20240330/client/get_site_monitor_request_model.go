// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSiteMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetSiteMonitorRequest struct {
}

func (s GetSiteMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSiteMonitorRequest) GoString() string {
	return s.String()
}

func (s *GetSiteMonitorRequest) Validate() error {
	return dara.Validate(s)
}
