// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteApplicationAssignmentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteApplicationAssignmentResponseBody
	GetRequestId() *string
}

type DeleteApplicationAssignmentResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// ABA822EE-85C2-4418-9577-A1831FC8466D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteApplicationAssignmentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteApplicationAssignmentResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteApplicationAssignmentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteApplicationAssignmentResponseBody) SetRequestId(v string) *DeleteApplicationAssignmentResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteApplicationAssignmentResponseBody) Validate() error {
	return dara.Validate(s)
}
