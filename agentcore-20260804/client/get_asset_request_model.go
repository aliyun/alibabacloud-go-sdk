// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetAssetRequest struct {
}

func (s GetAssetRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAssetRequest) GoString() string {
	return s.String()
}

func (s *GetAssetRequest) Validate() error {
	return dara.Validate(s)
}
