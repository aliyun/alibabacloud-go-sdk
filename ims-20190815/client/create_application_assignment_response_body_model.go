// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateApplicationAssignmentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateApplicationAssignmentResponseBody
	GetRequestId() *string
}

type CreateApplicationAssignmentResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 4507D1CD-526A-4E2B-A1E2-3AB045D1EE0B
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateApplicationAssignmentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateApplicationAssignmentResponseBody) GoString() string {
	return s.String()
}

func (s *CreateApplicationAssignmentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateApplicationAssignmentResponseBody) SetRequestId(v string) *CreateApplicationAssignmentResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateApplicationAssignmentResponseBody) Validate() error {
	return dara.Validate(s)
}
