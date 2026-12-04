// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSatelliteRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetSatelliteRequest struct {
}

func (s GetSatelliteRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteRequest) GoString() string {
	return s.String()
}

func (s *GetSatelliteRequest) Validate() error {
	return dara.Validate(s)
}
