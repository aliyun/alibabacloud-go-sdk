// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelRequestRateLimitRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetModelRequestRateLimitRequest struct {
}

func (s GetModelRequestRateLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModelRequestRateLimitRequest) GoString() string {
	return s.String()
}

func (s *GetModelRequestRateLimitRequest) Validate() error {
	return dara.Validate(s)
}
