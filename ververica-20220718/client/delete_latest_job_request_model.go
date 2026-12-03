// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLatestJobRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteLatestJobRequest struct {
}

func (s DeleteLatestJobRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteLatestJobRequest) GoString() string {
	return s.String()
}

func (s *DeleteLatestJobRequest) Validate() error {
	return dara.Validate(s)
}
