// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopPostTransferLogToSlsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StopPostTransferLogToSlsResponseBody
	GetRequestId() *string
}

type StopPostTransferLogToSlsResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StopPostTransferLogToSlsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StopPostTransferLogToSlsResponseBody) GoString() string {
	return s.String()
}

func (s *StopPostTransferLogToSlsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StopPostTransferLogToSlsResponseBody) SetRequestId(v string) *StopPostTransferLogToSlsResponseBody {
	s.RequestId = &v
	return s
}

func (s *StopPostTransferLogToSlsResponseBody) Validate() error {
	return dara.Validate(s)
}
