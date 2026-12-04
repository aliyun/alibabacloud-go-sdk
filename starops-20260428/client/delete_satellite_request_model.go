// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSatelliteRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteSatelliteRequest struct {
}

func (s DeleteSatelliteRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSatelliteRequest) GoString() string {
	return s.String()
}

func (s *DeleteSatelliteRequest) Validate() error {
	return dara.Validate(s)
}
