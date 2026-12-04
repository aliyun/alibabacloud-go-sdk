// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSatelliteExtensionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteSatelliteExtensionRequest struct {
}

func (s DeleteSatelliteExtensionRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSatelliteExtensionRequest) GoString() string {
	return s.String()
}

func (s *DeleteSatelliteExtensionRequest) Validate() error {
	return dara.Validate(s)
}
