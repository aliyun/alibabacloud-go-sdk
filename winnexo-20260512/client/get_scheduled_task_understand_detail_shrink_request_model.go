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
	DigitalEmployeeNameShrink *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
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
	SegmentsShrink *string `json:"segments,omitempty" xml:"segments,omitempty"`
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
