// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenQwenScanServiceRequest interface {
	dara.Model
	String() string
	GoString() string
}

type OpenQwenScanServiceRequest struct {
}

func (s OpenQwenScanServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s OpenQwenScanServiceRequest) GoString() string {
	return s.String()
}

func (s *OpenQwenScanServiceRequest) Validate() error {
	return dara.Validate(s)
}
