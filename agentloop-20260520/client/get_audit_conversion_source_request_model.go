// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAuditConversionSourceRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetAuditConversionSourceRequest struct {
}

func (s GetAuditConversionSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAuditConversionSourceRequest) GoString() string {
	return s.String()
}

func (s *GetAuditConversionSourceRequest) Validate() error {
	return dara.Validate(s)
}
