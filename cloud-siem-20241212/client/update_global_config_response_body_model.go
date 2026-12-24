// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGlobalConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateGlobalConfigResponseBody
	GetRequestId() *string
}

type UpdateGlobalConfigResponseBody struct {
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 4A15D31E-B38B-5F7F-8DC0-1C74408875AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateGlobalConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateGlobalConfigResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateGlobalConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateGlobalConfigResponseBody) SetRequestId(v string) *UpdateGlobalConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateGlobalConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
