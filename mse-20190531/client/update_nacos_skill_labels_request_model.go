// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillLabelsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *UpdateNacosSkillLabelsRequest
	GetInstanceId() *string
	SetLabels(v string) *UpdateNacosSkillLabelsRequest
	GetLabels() *string
	SetNamespaceId(v string) *UpdateNacosSkillLabelsRequest
	GetNamespaceId() *string
	SetSkillName(v string) *UpdateNacosSkillLabelsRequest
	GetSkillName() *string
}

type UpdateNacosSkillLabelsRequest struct {
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The JSON string for the version label mapping.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"latest":"0.0.2","stable":"0.0.1"}
	Labels *string `json:"Labels,omitempty" xml:"Labels,omitempty"`
	// The namespace ID of the destination Nacos instance. To use the default namespace, explicitly pass public.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The name of the Skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
}

func (s UpdateNacosSkillLabelsRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillLabelsRequest) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillLabelsRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateNacosSkillLabelsRequest) GetLabels() *string {
	return s.Labels
}

func (s *UpdateNacosSkillLabelsRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *UpdateNacosSkillLabelsRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *UpdateNacosSkillLabelsRequest) SetInstanceId(v string) *UpdateNacosSkillLabelsRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateNacosSkillLabelsRequest) SetLabels(v string) *UpdateNacosSkillLabelsRequest {
	s.Labels = &v
	return s
}

func (s *UpdateNacosSkillLabelsRequest) SetNamespaceId(v string) *UpdateNacosSkillLabelsRequest {
	s.NamespaceId = &v
	return s
}

func (s *UpdateNacosSkillLabelsRequest) SetSkillName(v string) *UpdateNacosSkillLabelsRequest {
	s.SkillName = &v
	return s
}

func (s *UpdateNacosSkillLabelsRequest) Validate() error {
	return dara.Validate(s)
}
