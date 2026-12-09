// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitNacosSkillVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *SubmitNacosSkillVersionResponseBody
	GetData() *string
	SetRequestId(v string) *SubmitNacosSkillVersionResponseBody
	GetRequestId() *string
}

type SubmitNacosSkillVersionResponseBody struct {
	// The skill version identifier returned for this submission.
	//
	// example:
	//
	// 0.0.2
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The unique identifier of the request, used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitNacosSkillVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitNacosSkillVersionResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitNacosSkillVersionResponseBody) GetData() *string {
	return s.Data
}

func (s *SubmitNacosSkillVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitNacosSkillVersionResponseBody) SetData(v string) *SubmitNacosSkillVersionResponseBody {
	s.Data = &v
	return s
}

func (s *SubmitNacosSkillVersionResponseBody) SetRequestId(v string) *SubmitNacosSkillVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitNacosSkillVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
