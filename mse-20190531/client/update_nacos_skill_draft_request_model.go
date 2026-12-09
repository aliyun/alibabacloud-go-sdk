// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateNacosSkillDraftRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommitMsg(v string) *UpdateNacosSkillDraftRequest
	GetCommitMsg() *string
	SetInstanceId(v string) *UpdateNacosSkillDraftRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *UpdateNacosSkillDraftRequest
	GetNamespaceId() *string
	SetSkillCard(v string) *UpdateNacosSkillDraftRequest
	GetSkillCard() *string
	SetSkillName(v string) *UpdateNacosSkillDraftRequest
	GetSkillName() *string
}

type UpdateNacosSkillDraftRequest struct {
	// The commit message.
	//
	// example:
	//
	// Update description
	CommitMsg *string `json:"CommitMsg,omitempty" xml:"CommitMsg,omitempty"`
	// The Nacos instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The namespace ID of the target Nacos instance. Explicitly pass public for the default namespace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The JSON string of the skill card, which contains the complete skill information.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"name":"customer-service-skill","description":"..."}
	SkillCard *string `json:"SkillCard,omitempty" xml:"SkillCard,omitempty"`
	// The skill name.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
}

func (s UpdateNacosSkillDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateNacosSkillDraftRequest) GoString() string {
	return s.String()
}

func (s *UpdateNacosSkillDraftRequest) GetCommitMsg() *string {
	return s.CommitMsg
}

func (s *UpdateNacosSkillDraftRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateNacosSkillDraftRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *UpdateNacosSkillDraftRequest) GetSkillCard() *string {
	return s.SkillCard
}

func (s *UpdateNacosSkillDraftRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *UpdateNacosSkillDraftRequest) SetCommitMsg(v string) *UpdateNacosSkillDraftRequest {
	s.CommitMsg = &v
	return s
}

func (s *UpdateNacosSkillDraftRequest) SetInstanceId(v string) *UpdateNacosSkillDraftRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateNacosSkillDraftRequest) SetNamespaceId(v string) *UpdateNacosSkillDraftRequest {
	s.NamespaceId = &v
	return s
}

func (s *UpdateNacosSkillDraftRequest) SetSkillCard(v string) *UpdateNacosSkillDraftRequest {
	s.SkillCard = &v
	return s
}

func (s *UpdateNacosSkillDraftRequest) SetSkillName(v string) *UpdateNacosSkillDraftRequest {
	s.SkillName = &v
	return s
}

func (s *UpdateNacosSkillDraftRequest) Validate() error {
	return dara.Validate(s)
}
