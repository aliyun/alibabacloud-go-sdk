// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindSatelliteMachineRequest interface {
	dara.Model
	String() string
	GoString() string
}

type UnbindSatelliteMachineRequest struct {
}

func (s UnbindSatelliteMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s UnbindSatelliteMachineRequest) GoString() string {
	return s.String()
}

func (s *UnbindSatelliteMachineRequest) Validate() error {
	return dara.Validate(s)
}
