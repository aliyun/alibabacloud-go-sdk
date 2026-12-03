// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLatestJobRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetLatestJobRequest struct {
}

func (s GetLatestJobRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLatestJobRequest) GoString() string {
	return s.String()
}

func (s *GetLatestJobRequest) Validate() error {
	return dara.Validate(s)
}
