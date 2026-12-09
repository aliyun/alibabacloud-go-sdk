// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForcePublishNacosSkillVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ForcePublishNacosSkillVersionResponseBody
	GetRequestId() *string
}

type ForcePublishNacosSkillVersionResponseBody struct {
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ForcePublishNacosSkillVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ForcePublishNacosSkillVersionResponseBody) GoString() string {
	return s.String()
}

func (s *ForcePublishNacosSkillVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ForcePublishNacosSkillVersionResponseBody) SetRequestId(v string) *ForcePublishNacosSkillVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *ForcePublishNacosSkillVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
