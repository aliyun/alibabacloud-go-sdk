// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFindingsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateFindingsResponseBody
	GetRequestId() *string
}

type UpdateFindingsResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-7890-ABCD-EF1234567890
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateFindingsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateFindingsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateFindingsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateFindingsResponseBody) SetRequestId(v string) *UpdateFindingsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateFindingsResponseBody) Validate() error {
	return dara.Validate(s)
}
