// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteWorkspaceCrossAccountAcrConfigRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteWorkspaceCrossAccountAcrConfigRequest struct {
}

func (s DeleteWorkspaceCrossAccountAcrConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteWorkspaceCrossAccountAcrConfigRequest) GoString() string {
	return s.String()
}

func (s *DeleteWorkspaceCrossAccountAcrConfigRequest) Validate() error {
	return dara.Validate(s)
}
