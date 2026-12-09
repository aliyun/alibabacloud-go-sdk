// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRedraftNacosSkillVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RedraftNacosSkillVersionResponseBody
	GetRequestId() *string
}

type RedraftNacosSkillVersionResponseBody struct {
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RedraftNacosSkillVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RedraftNacosSkillVersionResponseBody) GoString() string {
	return s.String()
}

func (s *RedraftNacosSkillVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RedraftNacosSkillVersionResponseBody) SetRequestId(v string) *RedraftNacosSkillVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *RedraftNacosSkillVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
