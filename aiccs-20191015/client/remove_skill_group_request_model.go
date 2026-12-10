// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveSkillGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *RemoveSkillGroupRequest
	GetClientToken() *string
	SetInstanceId(v string) *RemoveSkillGroupRequest
	GetInstanceId() *string
	SetSkillGroupId(v string) *RemoveSkillGroupRequest
	GetSkillGroupId() *string
}

type RemoveSkillGroupRequest struct {
	// The unique ID of the client request. This parameter is used to ensure the idempotence of the request. You can use a UUID to generate the ID.
	//
	// example:
	//
	// 46c1341e-2648-447a-****-70b6a298d94d
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The AICCS instance ID. You can obtain the ID from the <b>Instances</b> page in the left-side navigation pane of the [Artificial Intelligence Cloud Call Service console](https://aiccs.console.aliyun.com/overview).
	//
	// This parameter is required.
	//
	// example:
	//
	// ccc_xp_pre-cn-***
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The skill group ID. You can call the [QuerySkillGroups](https://www.alibabacloud.com/help/en/aiccs/developer-reference/api-aiccs-2019-10-15-queryskillgroups) operation and view the **SkillGroupId*	- response parameter to obtain the skill group ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	SkillGroupId *string `json:"SkillGroupId,omitempty" xml:"SkillGroupId,omitempty"`
}

func (s RemoveSkillGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveSkillGroupRequest) GoString() string {
	return s.String()
}

func (s *RemoveSkillGroupRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RemoveSkillGroupRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *RemoveSkillGroupRequest) GetSkillGroupId() *string {
	return s.SkillGroupId
}

func (s *RemoveSkillGroupRequest) SetClientToken(v string) *RemoveSkillGroupRequest {
	s.ClientToken = &v
	return s
}

func (s *RemoveSkillGroupRequest) SetInstanceId(v string) *RemoveSkillGroupRequest {
	s.InstanceId = &v
	return s
}

func (s *RemoveSkillGroupRequest) SetSkillGroupId(v string) *RemoveSkillGroupRequest {
	s.SkillGroupId = &v
	return s
}

func (s *RemoveSkillGroupRequest) Validate() error {
	return dara.Validate(s)
}
