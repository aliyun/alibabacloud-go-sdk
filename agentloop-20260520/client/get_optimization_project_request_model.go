// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOptimizationProjectRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetOptimizationProjectRequest struct {
}

func (s GetOptimizationProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOptimizationProjectRequest) GoString() string {
	return s.String()
}

func (s *GetOptimizationProjectRequest) Validate() error {
	return dara.Validate(s)
}
