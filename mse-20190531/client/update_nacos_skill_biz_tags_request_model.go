// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillBizTagsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizTags(v string) *UpdateNacosSkillBizTagsRequest
	GetBizTags() *string
	SetInstanceId(v string) *UpdateNacosSkillBizTagsRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *UpdateNacosSkillBizTagsRequest
	GetNamespaceId() *string
	SetSkillName(v string) *UpdateNacosSkillBizTagsRequest
	GetSkillName() *string
}

type UpdateNacosSkillBizTagsRequest struct {
	// The JSON array string of business tags.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["cs","qa","support"]
	BizTags *string `json:"BizTags,omitempty" xml:"BizTags,omitempty"`
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the destination Nacos instance. Explicitly pass public for the default namespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
}

func (s UpdateNacosSkillBizTagsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillBizTagsRequest) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillBizTagsRequest) GetBizTags() *string {
	return s.BizTags
}

func (s *UpdateNacosSkillBizTagsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateNacosSkillBizTagsRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *UpdateNacosSkillBizTagsRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *UpdateNacosSkillBizTagsRequest) SetBizTags(v string) *UpdateNacosSkillBizTagsRequest {
	s.BizTags = &v
	return s
}

func (s *UpdateNacosSkillBizTagsRequest) SetInstanceId(v string) *UpdateNacosSkillBizTagsRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateNacosSkillBizTagsRequest) SetNamespaceId(v string) *UpdateNacosSkillBizTagsRequest {
	s.NamespaceId = &v
	return s
}

func (s *UpdateNacosSkillBizTagsRequest) SetSkillName(v string) *UpdateNacosSkillBizTagsRequest {
	s.SkillName = &v
	return s
}

func (s *UpdateNacosSkillBizTagsRequest) Validate() error {
	return dara.Validate(s)
}
