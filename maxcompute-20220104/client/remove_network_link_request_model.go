// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveNetworkLinkRequest interface {
	dara.Model
	String() string
	GoString() string
}

type RemoveNetworkLinkRequest struct {
}

func (s RemoveNetworkLinkRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveNetworkLinkRequest) GoString() string {
	return s.String()
}

func (s *RemoveNetworkLinkRequest) Validate() error {
	return dara.Validate(s)
}
