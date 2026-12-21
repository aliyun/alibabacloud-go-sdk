// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelConcurrencyLimitRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetModelConcurrencyLimitRequest struct {
}

func (s GetModelConcurrencyLimitRequest) String() string {
	return dara.Prettify(s)
}

func (s GetModelConcurrencyLimitRequest) GoString() string {
	return s.String()
}

func (s *GetModelConcurrencyLimitRequest) Validate() error {
	return dara.Validate(s)
}
