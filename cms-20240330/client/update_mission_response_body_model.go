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
	// The unique identifier of the update request. You can use this ID to track and troubleshoot the call.
	//
	// example:
	//
	// 1A2B3C4D-5E6F-4A7B-8C9D-0A1B2C3D4E5F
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
