// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanMessageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateSessionScanMessageShrinkRequest
	GetAppToken() *string
	SetConfirmationTurnId(v string) *CreateSessionScanMessageShrinkRequest
	GetConfirmationTurnId() *string
	SetContent(v string) *CreateSessionScanMessageShrinkRequest
	GetContent() *string
	SetOpsUserCode(v string) *CreateSessionScanMessageShrinkRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateSessionScanMessageShrinkRequest
	GetOpsUserId() *string
	SetReferenceFileIdsShrink(v string) *CreateSessionScanMessageShrinkRequest
	GetReferenceFileIdsShrink() *string
	SetRequestKey(v string) *CreateSessionScanMessageShrinkRequest
	GetRequestKey() *string
	SetSegmentsShrink(v string) *CreateSessionScanMessageShrinkRequest
	GetSegmentsShrink() *string
	SetSkillCodesShrink(v string) *CreateSessionScanMessageShrinkRequest
	GetSkillCodesShrink() *string
	SetTargetSkillCode(v string) *CreateSessionScanMessageShrinkRequest
	GetTargetSkillCode() *string
	SetTaskKey(v string) *CreateSessionScanMessageShrinkRequest
	GetTaskKey() *string
	SetTenantId(v string) *CreateSessionScanMessageShrinkRequest
	GetTenantId() *string
}

type CreateSessionScanMessageShrinkRequest struct {
	// The platform application token issued by the console. If this parameter is passed, the operation is executed as the user specified by opsUserId or opsUserCode.
	//
	// example:
	//
	// wn_app_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
	AppToken *string `json:"appToken,omitempty" xml:"appToken,omitempty"`
	// The ID of the turn from which the candidate originates when confirming a credit skill candidate. You must also pass the target skill code.
	//
	// example:
	//
	// gen-01
	ConfirmationTurnId *string `json:"confirmationTurnId,omitempty" xml:"confirmationTurnId,omitempty"`
	// The text content. This parameter cannot be empty and can contain up to 20,000 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Summarize the reasons by position
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserId. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// alice
	OpsUserCode *string `json:"opsUserCode,omitempty" xml:"opsUserCode,omitempty"`
	// The proxy user identifier, which corresponds to the identifier configured in the application credentials (winnexo_uid, source_uid, or user attribute code). Pass either this parameter or opsUserCode. If both are passed, opsUserId takes precedence.
	//
	// example:
	//
	// 10001
	OpsUserId *string `json:"opsUserId,omitempty" xml:"opsUserId,omitempty"`
	// The IDs of accessible reference files. You can specify up to 20 IDs.
	//
	// example:
	//
	// ["file-01"]
	ReferenceFileIdsShrink *string `json:"referenceFileIds,omitempty" xml:"referenceFileIds,omitempty"`
	// The idempotency key for the same submission, which must be 1 to 128 characters in length. Use the original value for retries and a new value for new operations.
	//
	// This parameter is required.
	//
	// example:
	//
	// b67af4b4-23e9-4384-8bb1-1199fd2b67c4
	RequestKey *string `json:"requestKey,omitempty" xml:"requestKey,omitempty"`
	// The ordered text and skill reference segments. You can specify up to 100 segments.
	//
	// example:
	//
	// [{"type":"text","content":"Summarize the reasons by position"}]
	SegmentsShrink *string `json:"segments,omitempty" xml:"segments,omitempty"`
	// The codes of referenced skills. You can specify up to 20 codes, which must be consistent with the ordered reference segments.
	//
	// example:
	//
	// ["sales-report"]
	SkillCodesShrink *string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty"`
	// The code of the skill to be analyzed. This parameter can be specified only for credit analysis.
	//
	// example:
	//
	// sales-report
	TargetSkillCode *string `json:"targetSkillCode,omitempty" xml:"targetSkillCode,omitempty"`
	// The execution ID of a scan, which is returned by the run operation or the execution record list.
	//
	// This parameter is required.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
	// The tenant ID. This is a common parameter. If this parameter is not specified, the default tenant of the caller is used.
	//
	// example:
	//
	// 10000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateSessionScanMessageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanMessageShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateSessionScanMessageShrinkRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateSessionScanMessageShrinkRequest) GetConfirmationTurnId() *string {
	return s.ConfirmationTurnId
}

func (s *CreateSessionScanMessageShrinkRequest) GetContent() *string {
	return s.Content
}

func (s *CreateSessionScanMessageShrinkRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateSessionScanMessageShrinkRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateSessionScanMessageShrinkRequest) GetReferenceFileIdsShrink() *string {
	return s.ReferenceFileIdsShrink
}

func (s *CreateSessionScanMessageShrinkRequest) GetRequestKey() *string {
	return s.RequestKey
}

func (s *CreateSessionScanMessageShrinkRequest) GetSegmentsShrink() *string {
	return s.SegmentsShrink
}

func (s *CreateSessionScanMessageShrinkRequest) GetSkillCodesShrink() *string {
	return s.SkillCodesShrink
}

func (s *CreateSessionScanMessageShrinkRequest) GetTargetSkillCode() *string {
	return s.TargetSkillCode
}

func (s *CreateSessionScanMessageShrinkRequest) GetTaskKey() *string {
	return s.TaskKey
}

func (s *CreateSessionScanMessageShrinkRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateSessionScanMessageShrinkRequest) SetAppToken(v string) *CreateSessionScanMessageShrinkRequest {
	s.AppToken = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetConfirmationTurnId(v string) *CreateSessionScanMessageShrinkRequest {
	s.ConfirmationTurnId = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetContent(v string) *CreateSessionScanMessageShrinkRequest {
	s.Content = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetOpsUserCode(v string) *CreateSessionScanMessageShrinkRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetOpsUserId(v string) *CreateSessionScanMessageShrinkRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetReferenceFileIdsShrink(v string) *CreateSessionScanMessageShrinkRequest {
	s.ReferenceFileIdsShrink = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetRequestKey(v string) *CreateSessionScanMessageShrinkRequest {
	s.RequestKey = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetSegmentsShrink(v string) *CreateSessionScanMessageShrinkRequest {
	s.SegmentsShrink = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetSkillCodesShrink(v string) *CreateSessionScanMessageShrinkRequest {
	s.SkillCodesShrink = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetTargetSkillCode(v string) *CreateSessionScanMessageShrinkRequest {
	s.TargetSkillCode = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetTaskKey(v string) *CreateSessionScanMessageShrinkRequest {
	s.TaskKey = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) SetTenantId(v string) *CreateSessionScanMessageShrinkRequest {
	s.TenantId = &v
	return s
}

func (s *CreateSessionScanMessageShrinkRequest) Validate() error {
	return dara.Validate(s)
}
