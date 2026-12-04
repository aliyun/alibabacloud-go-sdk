// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNetworkLinksRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListNetworkLinksRequest struct {
}

func (s ListNetworkLinksRequest) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksRequest) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksRequest) Validate() error {
	return dara.Validate(s)
}
