// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillLabelsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateNacosSkillLabelsResponseBody
	GetRequestId() *string
}

type UpdateNacosSkillLabelsResponseBody struct {
	// The unique identifier of the request, used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateNacosSkillLabelsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillLabelsResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillLabelsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateNacosSkillLabelsResponseBody) SetRequestId(v string) *UpdateNacosSkillLabelsResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateNacosSkillLabelsResponseBody) Validate() error {
	return dara.Validate(s)
}
