// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSatelliteExtensionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetSatelliteExtensionRequest struct {
}

func (s GetSatelliteExtensionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionRequest) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionRequest) Validate() error {
	return dara.Validate(s)
}
