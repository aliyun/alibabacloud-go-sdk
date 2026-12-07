// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVirtualMcpToolValidationRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetVirtualMcpToolValidationRequest struct {
}

func (s GetVirtualMcpToolValidationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetVirtualMcpToolValidationRequest) GoString() string {
	return s.String()
}

func (s *GetVirtualMcpToolValidationRequest) Validate() error {
	return dara.Validate(s)
}
