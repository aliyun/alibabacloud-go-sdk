// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLicenseKeyRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetLicenseKeyRequest struct {
}

func (s GetLicenseKeyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLicenseKeyRequest) GoString() string {
	return s.String()
}

func (s *GetLicenseKeyRequest) Validate() error {
	return dara.Validate(s)
}
