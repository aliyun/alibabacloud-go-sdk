// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnbindSatelliteMachineResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UnbindSatelliteMachineResponseBody
	GetRequestId() *string
}

type UnbindSatelliteMachineResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UnbindSatelliteMachineResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnbindSatelliteMachineResponseBody) GoString() string {
	return s.String()
}

func (s *UnbindSatelliteMachineResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnbindSatelliteMachineResponseBody) SetRequestId(v string) *UnbindSatelliteMachineResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnbindSatelliteMachineResponseBody) Validate() error {
	return dara.Validate(s)
}
