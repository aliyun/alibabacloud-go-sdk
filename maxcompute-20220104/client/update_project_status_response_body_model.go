// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UpdateProjectStatusResponseBody
	GetData() *string
	SetRequestId(v string) *UpdateProjectStatusResponseBody
	GetRequestId() *string
}

type UpdateProjectStatusResponseBody struct {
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
	// 0b57ff8516661753149027084eadb8
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateProjectStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectStatusResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateProjectStatusResponseBody) GetData() *string {
	return s.Data
}

func (s *UpdateProjectStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateProjectStatusResponseBody) SetData(v string) *UpdateProjectStatusResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateProjectStatusResponseBody) SetRequestId(v string) *UpdateProjectStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateProjectStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
