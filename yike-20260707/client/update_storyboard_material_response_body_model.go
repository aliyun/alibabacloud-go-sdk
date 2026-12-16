// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateStoryboardMaterialResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateStoryboardMaterialResponseBody
	GetRequestId() *string
}

type UpdateStoryboardMaterialResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 12345678-1234-1234-1234-123456789abc
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateStoryboardMaterialResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateStoryboardMaterialResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateStoryboardMaterialResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateStoryboardMaterialResponseBody) SetRequestId(v string) *UpdateStoryboardMaterialResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateStoryboardMaterialResponseBody) Validate() error {
	return dara.Validate(s)
}
