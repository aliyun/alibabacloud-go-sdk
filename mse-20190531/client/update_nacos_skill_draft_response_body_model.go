// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillDraftResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateNacosSkillDraftResponseBody
	GetRequestId() *string
}

type UpdateNacosSkillDraftResponseBody struct {
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateNacosSkillDraftResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillDraftResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillDraftResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNacosSkillDraftResponseBody) SetRequestId(v string) *UpdateNacosSkillDraftResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNacosSkillDraftResponseBody) Validate() error {
	return dara.Validate(s)
}
