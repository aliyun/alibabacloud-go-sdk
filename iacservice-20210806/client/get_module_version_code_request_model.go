// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModuleVersionCodeRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetModuleVersionCodeRequest struct {
}

func (s GetModuleVersionCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModuleVersionCodeRequest) GoString() string {
	return s.String()
}

func (s *GetModuleVersionCodeRequest) Validate() error {
	return dara.Validate(s)
}
