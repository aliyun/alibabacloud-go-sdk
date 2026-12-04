// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectTrustedProjectsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateProjectTrustedProjectsResponseBody
	GetData() *string
	SetRequestId(v string) *UpdateProjectTrustedProjectsResponseBody
	GetRequestId() *string
}

type UpdateProjectTrustedProjectsResponseBody struct {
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
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateProjectTrustedProjectsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectTrustedProjectsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateProjectTrustedProjectsResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateProjectTrustedProjectsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateProjectTrustedProjectsResponseBody) SetData(v string) *UpdateProjectTrustedProjectsResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateProjectTrustedProjectsResponseBody) SetRequestId(v string) *UpdateProjectTrustedProjectsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateProjectTrustedProjectsResponseBody) Validate() error {
	return dara.Validate(s)
}
