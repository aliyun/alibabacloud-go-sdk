// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadNacosSkillViaOssResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *UploadNacosSkillViaOssResponseBody
	GetData() *string
	SetRequestId(v string) *UploadNacosSkillViaOssResponseBody
	GetRequestId() *string
}

type UploadNacosSkillViaOssResponseBody struct {
	// The name of the skill that is successfully uploaded to the destination Nacos instance and namespace.
	//
	// example:
	//
	// customer-service-skill
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The unique identifier of the request, which is used for troubleshooting.
	//
	// example:
	//
	// 01A21B08-0DD9-56B1-8946-3A0BB16A113E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UploadNacosSkillViaOssResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UploadNacosSkillViaOssResponseBody) GoString() string {
	return s.String()
}

func (s *UploadNacosSkillViaOssResponseBody) GetData() *string {
	return s.Data
}

func (s *UploadNacosSkillViaOssResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UploadNacosSkillViaOssResponseBody) SetData(v string) *UploadNacosSkillViaOssResponseBody {
	s.Data = &v
	return s
}

func (s *UploadNacosSkillViaOssResponseBody) SetRequestId(v string) *UploadNacosSkillViaOssResponseBody {
	s.RequestId = &v
	return s
}

func (s *UploadNacosSkillViaOssResponseBody) Validate() error {
	return dara.Validate(s)
}
