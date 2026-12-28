// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLicenseKeyRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteLicenseKeyRequest struct {
}

func (s DeleteLicenseKeyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteLicenseKeyRequest) GoString() string {
	return s.String()
}

func (s *DeleteLicenseKeyRequest) Validate() error {
	return dara.Validate(s)
}
