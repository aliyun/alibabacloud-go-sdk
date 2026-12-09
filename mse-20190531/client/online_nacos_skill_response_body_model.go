// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnlineNacosSkillResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *OnlineNacosSkillResponseBody
	GetRequestId() *string
}

type OnlineNacosSkillResponseBody struct {
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s OnlineNacosSkillResponseBody) String() string {
	return dara.Prettify(s)
}

func (s OnlineNacosSkillResponseBody) GoString() string {
	return s.String()
}

func (s *OnlineNacosSkillResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *OnlineNacosSkillResponseBody) SetRequestId(v string) *OnlineNacosSkillResponseBody {
	s.RequestId = &v
	return s
}

func (s *OnlineNacosSkillResponseBody) Validate() error {
	return dara.Validate(s)
}
