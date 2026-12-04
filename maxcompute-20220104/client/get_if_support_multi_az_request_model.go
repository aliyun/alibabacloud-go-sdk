// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIfSupportMultiAzRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetIfSupportMultiAzRequest struct {
}

func (s GetIfSupportMultiAzRequest) String() string {
	return dara.Prettify(s)
}

func (s GetIfSupportMultiAzRequest) GoString() string {
	return s.String()
}

func (s *GetIfSupportMultiAzRequest) Validate() error {
	return dara.Validate(s)
}
