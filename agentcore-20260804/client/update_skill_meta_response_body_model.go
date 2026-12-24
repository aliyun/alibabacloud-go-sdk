// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSkillMetaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateSkillMetaResponseBody
	GetRequestId() *string
}

type UpdateSkillMetaResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-47A8-90AB-CDEF12345678
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateSkillMetaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSkillMetaResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSkillMetaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSkillMetaResponseBody) SetRequestId(v string) *UpdateSkillMetaResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSkillMetaResponseBody) Validate() error {
	return dara.Validate(s)
}
