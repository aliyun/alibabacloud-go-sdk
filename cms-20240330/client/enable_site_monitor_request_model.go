// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnableSiteMonitorRequest interface {
  dara.Model
  String() string
  GoString() string
}

type EnableSiteMonitorRequest struct {
}

func (s EnableSiteMonitorRequest) String() string {
  return dara.Prettify(s)
}

func (s EnableSiteMonitorRequest) GoString() string {
  return s.String()
}

func (s *EnableSiteMonitorRequest) Validate() error {
  return dara.Validate(s)
}

