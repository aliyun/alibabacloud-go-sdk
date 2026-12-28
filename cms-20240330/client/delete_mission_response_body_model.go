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
	// The ID of the request. You can use this ID to troubleshoot API call issues.
	//
	// example:
	//
	// 48B7D2CA-315F-4C2D-A786-9E3AB4CDE5F1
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
