// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopPostTransferLogToSlsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type StopPostTransferLogToSlsRequest struct {
}

func (s StopPostTransferLogToSlsRequest) String() string {
	return dara.Prettify(s)
}

func (s StopPostTransferLogToSlsRequest) GoString() string {
	return s.String()
}

func (s *StopPostTransferLogToSlsRequest) Validate() error {
	return dara.Validate(s)
}
