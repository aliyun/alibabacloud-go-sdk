// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateMissionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateMissionResponseBody
	GetRequestId() *string
}

type UpdateMissionResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateMissionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateMissionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateMissionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateMissionResponseBody) SetRequestId(v string) *UpdateMissionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateMissionResponseBody) Validate() error {
	return dara.Validate(s)
}
