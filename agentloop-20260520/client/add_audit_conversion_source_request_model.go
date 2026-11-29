// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddAuditConversionSourceRequest interface {
	dara.Model
	String() string
	GoString() string
}

type AddAuditConversionSourceRequest struct {
}

func (s AddAuditConversionSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s AddAuditConversionSourceRequest) GoString() string {
	return s.String()
}

func (s *AddAuditConversionSourceRequest) Validate() error {
	return dara.Validate(s)
}
