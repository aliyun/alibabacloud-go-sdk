// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExistLxResourcesRequest interface {
  dara.Model
  String() string
  GoString() string
}

type ExistLxResourcesRequest struct {
}

func (s ExistLxResourcesRequest) String() string {
  return dara.Prettify(s)
}

func (s ExistLxResourcesRequest) GoString() string {
  return s.String()
}

func (s *ExistLxResourcesRequest) Validate() error {
  return dara.Validate(s)
}

