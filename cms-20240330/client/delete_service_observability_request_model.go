// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteServiceObservabilityRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteServiceObservabilityRequest struct {
}

func (s DeleteServiceObservabilityRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteServiceObservabilityRequest) GoString() string {
	return s.String()
}

func (s *DeleteServiceObservabilityRequest) Validate() error {
	return dara.Validate(s)
}
