// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectSecurityResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateProjectSecurityResponseBody
	GetData() *string
	SetRequestId(v string) *UpdateProjectSecurityResponseBody
	GetRequestId() *string
}

type UpdateProjectSecurityResponseBody struct {
	// The returned result.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0b57ff7c16642728926458587eb983
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateProjectSecurityResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectSecurityResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateProjectSecurityResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateProjectSecurityResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateProjectSecurityResponseBody) SetData(v string) *UpdateProjectSecurityResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateProjectSecurityResponseBody) SetRequestId(v string) *UpdateProjectSecurityResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateProjectSecurityResponseBody) Validate() error {
	return dara.Validate(s)
}
