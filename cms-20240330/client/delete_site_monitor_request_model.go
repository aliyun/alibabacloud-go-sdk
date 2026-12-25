// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSiteMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteSiteMonitorRequest struct {
}

func (s DeleteSiteMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSiteMonitorRequest) GoString() string {
	return s.String()
}

func (s *DeleteSiteMonitorRequest) Validate() error {
	return dara.Validate(s)
}
