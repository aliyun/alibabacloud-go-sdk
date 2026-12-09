// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPublishNacosSkillVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *PublishNacosSkillVersionResponseBody
	GetRequestId() *string
}

type PublishNacosSkillVersionResponseBody struct {
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s PublishNacosSkillVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s PublishNacosSkillVersionResponseBody) GoString() string {
	return s.String()
}

func (s *PublishNacosSkillVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *PublishNacosSkillVersionResponseBody) SetRequestId(v string) *PublishNacosSkillVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *PublishNacosSkillVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
