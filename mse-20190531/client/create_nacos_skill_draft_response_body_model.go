// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNacosSkillDraftResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateNacosSkillDraftResponseBody
	GetData() *string
	SetRequestId(v string) *CreateNacosSkillDraftResponseBody
	GetRequestId() *string
}

type CreateNacosSkillDraftResponseBody struct {
	// The version number of the skill draft created in this request.
	//
	// example:
	//
	// 0.0.2
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateNacosSkillDraftResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateNacosSkillDraftResponseBody) GoString() string {
	return s.String()
}

func (s *CreateNacosSkillDraftResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateNacosSkillDraftResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateNacosSkillDraftResponseBody) SetData(v string) *CreateNacosSkillDraftResponseBody {
	s.Data = &v
	return s
}

func (s *CreateNacosSkillDraftResponseBody) SetRequestId(v string) *CreateNacosSkillDraftResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateNacosSkillDraftResponseBody) Validate() error {
	return dara.Validate(s)
}
