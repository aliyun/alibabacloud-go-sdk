// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInitializeSyntheticsResourcesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *InitializeSyntheticsResourcesResponseBody
	GetRequestId() *string
}

type InitializeSyntheticsResourcesResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 7C3A016E-2C2D-4A15-8539-18CDE7634A5B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s InitializeSyntheticsResourcesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s InitializeSyntheticsResourcesResponseBody) GoString() string {
	return s.String()
}

func (s *InitializeSyntheticsResourcesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *InitializeSyntheticsResourcesResponseBody) SetRequestId(v string) *InitializeSyntheticsResourcesResponseBody {
	s.RequestId = &v
	return s
}

func (s *InitializeSyntheticsResourcesResponseBody) Validate() error {
	return dara.Validate(s)
}
