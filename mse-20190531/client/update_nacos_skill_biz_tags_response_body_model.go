// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillBizTagsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateNacosSkillBizTagsResponseBody
	GetRequestId() *string
}

type UpdateNacosSkillBizTagsResponseBody struct {
	// The unique identifier of the request, used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateNacosSkillBizTagsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillBizTagsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillBizTagsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNacosSkillBizTagsResponseBody) SetRequestId(v string) *UpdateNacosSkillBizTagsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNacosSkillBizTagsResponseBody) Validate() error {
	return dara.Validate(s)
}
