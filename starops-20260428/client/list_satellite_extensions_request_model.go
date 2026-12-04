// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatelliteExtensionsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListSatelliteExtensionsRequest struct {
}

func (s ListSatelliteExtensionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsRequest) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsRequest) Validate() error {
	return dara.Validate(s)
}
