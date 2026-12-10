// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManagedCollectorRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteManagedCollectorRequest struct {
}

func (s DeleteManagedCollectorRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteManagedCollectorRequest) GoString() string {
	return s.String()
}

func (s *DeleteManagedCollectorRequest) Validate() error {
	return dara.Validate(s)
}
