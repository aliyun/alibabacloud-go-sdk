// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNacosSkillDraftRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBasedOnVersion(v string) *CreateNacosSkillDraftRequest
	GetBasedOnVersion() *string
	SetCommitMsg(v string) *CreateNacosSkillDraftRequest
	GetCommitMsg() *string
	SetInstanceId(v string) *CreateNacosSkillDraftRequest
	GetInstanceId() *string
	SetNamespaceId(v string) *CreateNacosSkillDraftRequest
	GetNamespaceId() *string
	SetSkillCard(v string) *CreateNacosSkillDraftRequest
	GetSkillCard() *string
	SetSkillName(v string) *CreateNacosSkillDraftRequest
	GetSkillName() *string
	SetTargetVersion(v string) *CreateNacosSkillDraftRequest
	GetTargetVersion() *string
}

type CreateNacosSkillDraftRequest struct {
	// The version based on which the skill is forked. If you do not specify this parameter, a new skill is created.
	//
	// example:
	//
	// 0.0.1
	BasedOnVersion *string `json:"BasedOnVersion,omitempty" xml:"BasedOnVersion,omitempty"`
	// The commit message.
	//
	// example:
	//
	// Initial version
	CommitMsg *string `json:"CommitMsg,omitempty" xml:"CommitMsg,omitempty"`
	// The ID of the Nacos instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// mse-cn-0d9example
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The ID of the namespace in the specified Nacos instance. To use the default namespace, explicitly specify public.
	//
	// This parameter is required.
	//
	// example:
	//
	// 550e8400-e29b-41d4-a716-446655440000
	NamespaceId *string `json:"NamespaceId,omitempty" xml:"NamespaceId,omitempty"`
	// The JSON string of the skill card, which contains the complete skill information.
	//
	// example:
	//
	// {"name":"customer-service-skill","description":"..."}
	SkillCard *string `json:"SkillCard,omitempty" xml:"SkillCard,omitempty"`
	// The name of the skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// customer-service-skill
	SkillName *string `json:"SkillName,omitempty" xml:"SkillName,omitempty"`
	// The specified draft version number. If you do not specify this parameter, the version number is automatically incremented.
	//
	// example:
	//
	// 0.0.2
	TargetVersion *string `json:"TargetVersion,omitempty" xml:"TargetVersion,omitempty"`
}

func (s CreateNacosSkillDraftRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateNacosSkillDraftRequest) GoString() string {
	return s.String()
}

func (s *CreateNacosSkillDraftRequest) GetBasedOnVersion() *string {
	return s.BasedOnVersion
}

func (s *CreateNacosSkillDraftRequest) GetCommitMsg() *string {
	return s.CommitMsg
}

func (s *CreateNacosSkillDraftRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateNacosSkillDraftRequest) GetNamespaceId() *string {
	return s.NamespaceId
}

func (s *CreateNacosSkillDraftRequest) GetSkillCard() *string {
	return s.SkillCard
}

func (s *CreateNacosSkillDraftRequest) GetSkillName() *string {
	return s.SkillName
}

func (s *CreateNacosSkillDraftRequest) GetTargetVersion() *string {
	return s.TargetVersion
}

func (s *CreateNacosSkillDraftRequest) SetBasedOnVersion(v string) *CreateNacosSkillDraftRequest {
	s.BasedOnVersion = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) SetCommitMsg(v string) *CreateNacosSkillDraftRequest {
	s.CommitMsg = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) SetInstanceId(v string) *CreateNacosSkillDraftRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) SetNamespaceId(v string) *CreateNacosSkillDraftRequest {
	s.NamespaceId = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) SetSkillCard(v string) *CreateNacosSkillDraftRequest {
	s.SkillCard = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) SetSkillName(v string) *CreateNacosSkillDraftRequest {
	s.SkillName = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) SetTargetVersion(v string) *CreateNacosSkillDraftRequest {
	s.TargetVersion = &v
	return s
}

func (s *CreateNacosSkillDraftRequest) Validate() error {
	return dara.Validate(s)
}
