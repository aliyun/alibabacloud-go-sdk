// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMissionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteMissionResponseBody
	GetRequestId() *string
}

type DeleteMissionResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteMissionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteMissionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteMissionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteMissionResponseBody) SetRequestId(v string) *DeleteMissionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteMissionResponseBody) Validate() error {
	return dara.Validate(s)
}
