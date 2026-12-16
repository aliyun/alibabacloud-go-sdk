// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateStoryboardShotResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateStoryboardShotResponseBody
	GetRequestId() *string
}

type UpdateStoryboardShotResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 01A1804C-1325-5722-A8BE-0E44218B2719
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateStoryboardShotResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateStoryboardShotResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateStoryboardShotResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateStoryboardShotResponseBody) SetRequestId(v string) *UpdateStoryboardShotResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateStoryboardShotResponseBody) Validate() error {
	return dara.Validate(s)
}
