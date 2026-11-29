// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveAuditConversionSourceRequest interface {
	dara.Model
	String() string
	GoString() string
}

type RemoveAuditConversionSourceRequest struct {
}

func (s RemoveAuditConversionSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveAuditConversionSourceRequest) GoString() string {
	return s.String()
}

func (s *RemoveAuditConversionSourceRequest) Validate() error {
	return dara.Validate(s)
}
