// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentApiGrayStatusRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetIncidentApiGrayStatusRequest struct {
}

func (s GetIncidentApiGrayStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentApiGrayStatusRequest) GoString() string {
	return s.String()
}

func (s *GetIncidentApiGrayStatusRequest) Validate() error {
	return dara.Validate(s)
}
