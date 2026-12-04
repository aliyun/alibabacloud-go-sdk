// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNetworkLinkRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetNetworkLinkRequest struct {
}

func (s GetNetworkLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetNetworkLinkRequest) GoString() string {
	return s.String()
}

func (s *GetNetworkLinkRequest) Validate() error {
	return dara.Validate(s)
}
