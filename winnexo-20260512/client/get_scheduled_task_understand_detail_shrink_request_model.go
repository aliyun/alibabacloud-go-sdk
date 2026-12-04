// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetScheduledTaskUnderstandDetailShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetAppToken() *string
	SetCollaborationGroupId(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetCollaborationGroupId() *string
	SetDigitalEmployeeNameShrink(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetDigitalEmployeeNameShrink() *string
	SetOpsUserCode(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetOpsUserId() *string
	SetSegmentsShrink(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetSegmentsShrink() *string
	SetTenantId(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetTenantId() *string
	SetUserInput(v string) *GetScheduledTaskUnderstandDetailShrinkRequest
	GetUserInput() *string
}

type GetScheduledTaskUnderstandDetailShrinkRequest struct {
	// The platform application token issued by the console. If you pass this parameter, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the collaboration group to which the task belongs, such as cg_101. If you pass this parameter, a group space task is created, and the caller must be a valid group member. If this parameter is empty, a personal task is created.
	//
	// example:
	//
	// exampleCollaborationGroupId
	CollaborationGroupId *string `json:"collaborationGroupId,omitempty" xml:"collaborationGroupId,omitempty"`
	// The name of the active digital employee. This parameter is empty if no digital employee is configured.
	//
	// This parameter is required.
	//
	// example:
	//
	// ["pcitc-magent"]
	DigitalEmployeeNameShrink *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The proxy user code, which is unique within the tenant. This parameter is used only when the application credential is configured as source_uid.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user ID, which is the WINNEXO platform user ID. This parameter is used only when the application credential is configured as winnexo_uid.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The segments.
	SegmentsShrink *string `json:"segments,omitempty" xml:"segments,omitempty"`
	// The ID of the effective tenant.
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

func (s GetScheduledTaskUnderstandDetailShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s GetScheduledTaskUnderstandDetailShrinkRequest) GoString() string {
	return s.String()
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetCollaborationGroupId() *string {
	return s.CollaborationGroupId
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetDigitalEmployeeNameShrink() *string {
	return s.DigitalEmployeeNameShrink
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetSegmentsShrink() *string {
	return s.SegmentsShrink
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) GetUserInput() *string {
	return s.UserInput
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetAppToken(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetCollaborationGroupId(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.CollaborationGroupId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetDigitalEmployeeNameShrink(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.DigitalEmployeeNameShrink = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetOpsUserCode(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetOpsUserId(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetSegmentsShrink(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.SegmentsShrink = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetTenantId(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) SetUserInput(v string) *GetScheduledTaskUnderstandDetailShrinkRequest {
	s.UserInput = &v
	return s
}

func (s *GetScheduledTaskUnderstandDetailShrinkRequest) Validate() error {
	return dara.Validate(s)
}
