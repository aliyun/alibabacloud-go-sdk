// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetScheduledTaskUnderstandDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetScheduledTaskUnderstandDetailRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GetScheduledTaskUnderstandDetailRequest
	GetCollaborationGroupId() *string
	SetDigitalEmployeeName(v []*string) *GetScheduledTaskUnderstandDetailRequest
	GetDigitalEmployeeName() []*string
	SetOpsUserCode(v string) *GetScheduledTaskUnderstandDetailRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetScheduledTaskUnderstandDetailRequest
	GetOpsUserId() *string
	SetSegments(v []*GetScheduledTaskUnderstandDetailRequestSegments) *GetScheduledTaskUnderstandDetailRequest
	GetSegments() []*GetScheduledTaskUnderstandDetailRequestSegments
	SetTenantId(v string) *GetScheduledTaskUnderstandDetailRequest
	GetTenantId() *string
	SetUserInput(v string) *GetScheduledTaskUnderstandDetailRequest
	GetUserInput() *string
}

type GetScheduledTaskUnderstandDetailRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the associated collaboration group, such as cg_101. If this parameter is passed, a group workspace task is created, and the caller must be a valid group member. If this parameter is empty, a personal task is created.
	//
	// example:
	//
	// exampleCollaborationGroupId
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The name of the currently effective digital employee. This parameter is empty if it is not configured.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["pcitc-magent"]
	DigitalEmployeeName []*string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty" type:"Repeated"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier value, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The segments.
	Segments []*GetScheduledTaskUnderstandDetailRequestSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
	// The effective tenant ID.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The natural language task description.
	//
	// example:
	//
	// string_value
	UserInput *string `json:"userInput,omitempty" xml:"userInput,omitempty"`
}

func (s GetScheduledTaskUnderstandDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetScheduledTaskUnderstandDetailRequest) GoString() string {
	return s.String()
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetDigitalEmployeeName() []*string {
	return s.DigitalEmployeeName
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetSegments() []*GetScheduledTaskUnderstandDetailRequestSegments {
	return s.Segments
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetScheduledTaskUnderstandDetailRequest) GetUserInput() *string {
	return s.UserInput
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetAppToken(v string) *GetScheduledTaskUnderstandDetailRequest {
	s.AppToken = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetCollaborationGroupId(v string) *GetScheduledTaskUnderstandDetailRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetDigitalEmployeeName(v []*string) *GetScheduledTaskUnderstandDetailRequest {
	s.DigitalEmployeeName = v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetOpsUserCode(v string) *GetScheduledTaskUnderstandDetailRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetOpsUserId(v string) *GetScheduledTaskUnderstandDetailRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetSegments(v []*GetScheduledTaskUnderstandDetailRequestSegments) *GetScheduledTaskUnderstandDetailRequest {
	s.Segments = v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetTenantId(v string) *GetScheduledTaskUnderstandDetailRequest {
	s.TenantId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) SetUserInput(v string) *GetScheduledTaskUnderstandDetailRequest {
	s.UserInput = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequest) Validate() error {
	if s.Segments != nil {
		for _, item := range s.Segments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetScheduledTaskUnderstandDetailRequestSegments struct {
	// The text generated by the model.
	//
	// example:
	//
	// Sample content
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// Specifies whether to enable the backfill policy. If this parameter is not passed or is set to true, the policy is enabled. If it is set to false, the policy is disabled but the configuration is retained.
	//
	// example:
	//
	// true
	Enabled *string `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name.
	//
	// example:
	//
	// Sample name.pdf
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The ID of the recommended item, which can be a feedId or a micro-application ID.
	//
	// example:
	//
	// exampleObjectId
	ObjectId *string `json:"objectId,omitempty" xml:"objectId,omitempty"`
	// The object type, such as customer. This parameter has a value when type is set to mention.
	//
	// example:
	//
	// string_value
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// The skill code. This parameter has a value when type is set to skill.
	//
	// example:
	//
	// string_value
	SkillCode *string `json:"skillCode,omitempty" xml:"skillCode,omitempty"`
	// The element type. Valid values: text, web_search, mention, and skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetScheduledTaskUnderstandDetailRequestSegments) String() string {
	return dara.Prettify(s)
}

func (s GetScheduledTaskUnderstandDetailRequestSegments) GoString() string {
	return s.String()
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetContent() *string {
	return s.Content
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetEnabled() *string {
	return s.Enabled
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetName() *string {
	return s.Name
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetObjectId() *string {
	return s.ObjectId
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetSkillCode() *string {
	return s.SkillCode
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) GetType() *string {
	return s.Type
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetContent(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.Content = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetEnabled(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.Enabled = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetName(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.Name = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetObjectId(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.ObjectId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetObjectType(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.ObjectType = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetSkillCode(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.SkillCode = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) SetType(v string) *GetScheduledTaskUnderstandDetailRequestSegments {
	s.Type = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailRequestSegments) Validate() error {
	return dara.Validate(s)
}
