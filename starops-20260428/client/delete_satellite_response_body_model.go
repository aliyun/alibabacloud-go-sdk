// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSatelliteResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteSatelliteResponseBody
	GetRequestId() *string
}

type DeleteSatelliteResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteSatelliteResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSatelliteResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSatelliteResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSatelliteResponseBody) SetRequestId(v string) *DeleteSatelliteResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSatelliteResponseBody) Validate() error {
	return dara.Validate(s)
}
