// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSupportedRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListSupportedRegionsRequest struct {
}

func (s ListSupportedRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedRegionsRequest) GoString() string {
	return s.String()
}

func (s *ListSupportedRegionsRequest) Validate() error {
	return dara.Validate(s)
}
