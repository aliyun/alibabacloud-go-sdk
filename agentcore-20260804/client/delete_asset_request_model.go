// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAssetRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteAssetRequest struct {
}

func (s DeleteAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetRequest) GoString() string {
	return s.String()
}

func (s *DeleteAssetRequest) Validate() error {
	return dara.Validate(s)
}
