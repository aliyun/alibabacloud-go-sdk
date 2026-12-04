// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAvailableReplicationRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListAvailableReplicationRegionsRequest struct {
}

func (s ListAvailableReplicationRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAvailableReplicationRegionsRequest) GoString() string {
	return s.String()
}

func (s *ListAvailableReplicationRegionsRequest) Validate() error {
	return dara.Validate(s)
}
