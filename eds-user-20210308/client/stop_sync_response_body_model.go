// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StopSyncResponseBody
	GetRequestId() *string
}

type StopSyncResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StopSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StopSyncResponseBody) GoString() string {
	return s.String()
}

func (s *StopSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StopSyncResponseBody) SetRequestId(v string) *StopSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *StopSyncResponseBody) Validate() error {
	return dara.Validate(s)
}
