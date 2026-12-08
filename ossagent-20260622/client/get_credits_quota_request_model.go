// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCreditsQuotaRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetCreditsQuotaRequest struct {
}

func (s GetCreditsQuotaRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCreditsQuotaRequest) GoString() string {
	return s.String()
}

func (s *GetCreditsQuotaRequest) Validate() error {
	return dara.Validate(s)
}
