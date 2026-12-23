// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStackTriggerResultRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetStackTriggerResultRequest struct {
}

func (s GetStackTriggerResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetStackTriggerResultRequest) GoString() string {
	return s.String()
}

func (s *GetStackTriggerResultRequest) Validate() error {
	return dara.Validate(s)
}
