// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCreditsUsageRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetCreditsUsageRequest struct {
}

func (s GetCreditsUsageRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCreditsUsageRequest) GoString() string {
	return s.String()
}

func (s *GetCreditsUsageRequest) Validate() error {
	return dara.Validate(s)
}
