// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNacosSkillResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteNacosSkillResponseBody
	GetRequestId() *string
}

type DeleteNacosSkillResponseBody struct {
	// The unique identifier of the request, used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteNacosSkillResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteNacosSkillResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteNacosSkillResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteNacosSkillResponseBody) SetRequestId(v string) *DeleteNacosSkillResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteNacosSkillResponseBody) Validate() error {
	return dara.Validate(s)
}
