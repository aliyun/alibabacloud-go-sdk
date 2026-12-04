// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecheckSatelliteExtensionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type RecheckSatelliteExtensionRequest struct {
}

func (s RecheckSatelliteExtensionRequest) String() string {
	return dara.Prettify(s)
}

func (s RecheckSatelliteExtensionRequest) GoString() string {
	return s.String()
}

func (s *RecheckSatelliteExtensionRequest) Validate() error {
	return dara.Validate(s)
}
