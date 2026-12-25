// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSiteMonitorRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DisableSiteMonitorRequest struct {
}

func (s DisableSiteMonitorRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableSiteMonitorRequest) GoString() string {
	return s.String()
}

func (s *DisableSiteMonitorRequest) Validate() error {
	return dara.Validate(s)
}
