// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSparkSessionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetSparkSessionRequest struct {
}

func (s GetSparkSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSparkSessionRequest) GoString() string {
	return s.String()
}

func (s *GetSparkSessionRequest) Validate() error {
	return dara.Validate(s)
}
