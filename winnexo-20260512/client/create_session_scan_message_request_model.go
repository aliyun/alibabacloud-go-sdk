// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanMessageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppToken(v string) *CreateSessionScanMessageRequest
	GetAppToken() *string
	SetConfirmationTurnId(v string) *CreateSessionScanMessageRequest
	GetConfirmationTurnId() *string
	SetContent(v string) *CreateSessionScanMessageRequest
	GetContent() *string
	SetOpsUserCode(v string) *CreateSessionScanMessageRequest
	GetOpsUserCode() *string
	SetOpsUserId(v string) *CreateSessionScanMessageRequest
	GetOpsUserId() *string
	SetReferenceFileIds(v []*string) *CreateSessionScanMessageRequest
	GetReferenceFileIds() []*string
	SetRequestKey(v string) *CreateSessionScanMessageRequest
	GetRequestKey() *string
	SetSegments(v []*CreateSessionScanMessageRequestSegments) *CreateSessionScanMessageRequest
	GetSegments() []*CreateSessionScanMessageRequestSegments
	SetSkillCodes(v []*string) *CreateSessionScanMessageRequest
	GetSkillCodes() []*string
	SetTargetSkillCode(v string) *CreateSessionScanMessageRequest
	GetTargetSkillCode() *string
	SetTaskKey(v string) *CreateSessionScanMessageRequest
	GetTaskKey() *string
	SetTenantId(v string) *CreateSessionScanMessageRequest
	GetTenantId() *string
}

type CreateSessionScanMessageRequest struct {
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
	ReferenceFileIds []*string `json:"referenceFileIds,omitempty" xml:"referenceFileIds,omitempty" type:"Repeated"`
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
	Segments []*CreateSessionScanMessageRequestSegments `json:"segments,omitempty" xml:"segments,omitempty" type:"Repeated"`
	// The codes of referenced skills. You can specify up to 20 codes, which must be consistent with the ordered reference segments.
	//
	// example:
	//
	// ["sales-report"]
	SkillCodes []*string `json:"skillCodes,omitempty" xml:"skillCodes,omitempty" type:"Repeated"`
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

func (s CreateSessionScanMessageRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanMessageRequest) GoString() string {
	return s.String()
}

func (s *CreateSessionScanMessageRequest) GetAppToken() *string {
	return s.AppToken
}

func (s *CreateSessionScanMessageRequest) GetConfirmationTurnId() *string {
	return s.ConfirmationTurnId
}

func (s *CreateSessionScanMessageRequest) GetContent() *string {
	return s.Content
}

func (s *CreateSessionScanMessageRequest) GetOpsUserCode() *string {
	return s.OpsUserCode
}

func (s *CreateSessionScanMessageRequest) GetOpsUserId() *string {
	return s.OpsUserId
}

func (s *CreateSessionScanMessageRequest) GetReferenceFileIds() []*string {
	return s.ReferenceFileIds
}

func (s *CreateSessionScanMessageRequest) GetRequestKey() *string {
	return s.RequestKey
}

func (s *CreateSessionScanMessageRequest) GetSegments() []*CreateSessionScanMessageRequestSegments {
	return s.Segments
}

func (s *CreateSessionScanMessageRequest) GetSkillCodes() []*string {
	return s.SkillCodes
}

func (s *CreateSessionScanMessageRequest) GetTargetSkillCode() *string {
	return s.TargetSkillCode
}

func (s *CreateSessionScanMessageRequest) GetTaskKey() *string {
	return s.TaskKey
}

func (s *CreateSessionScanMessageRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateSessionScanMessageRequest) SetAppToken(v string) *CreateSessionScanMessageRequest {
	s.AppToken = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetConfirmationTurnId(v string) *CreateSessionScanMessageRequest {
	s.ConfirmationTurnId = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetContent(v string) *CreateSessionScanMessageRequest {
	s.Content = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetOpsUserCode(v string) *CreateSessionScanMessageRequest {
	s.OpsUserCode = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetOpsUserId(v string) *CreateSessionScanMessageRequest {
	s.OpsUserId = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetReferenceFileIds(v []*string) *CreateSessionScanMessageRequest {
	s.ReferenceFileIds = v
	return s
}

func (s *CreateSessionScanMessageRequest) SetRequestKey(v string) *CreateSessionScanMessageRequest {
	s.RequestKey = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetSegments(v []*CreateSessionScanMessageRequestSegments) *CreateSessionScanMessageRequest {
	s.Segments = v
	return s
}

func (s *CreateSessionScanMessageRequest) SetSkillCodes(v []*string) *CreateSessionScanMessageRequest {
	s.SkillCodes = v
	return s
}

func (s *CreateSessionScanMessageRequest) SetTargetSkillCode(v string) *CreateSessionScanMessageRequest {
	s.TargetSkillCode = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetTaskKey(v string) *CreateSessionScanMessageRequest {
	s.TaskKey = &v
	return s
}

func (s *CreateSessionScanMessageRequest) SetTenantId(v string) *CreateSessionScanMessageRequest {
	s.TenantId = &v
	return s
}

func (s *CreateSessionScanMessageRequest) Validate() error {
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

type CreateSessionScanMessageRequestSegments struct {
	// The text content. This parameter cannot be empty and can contain up to 20,000 characters.
	//
	// example:
	//
	// Summarize the reasons by position
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The display name of the skill reference segment.
	//
	// example:
	//
	// Sales Report
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The unique code of the skill.
	//
	// example:
	//
	// sales-report
	SkillCode *string `json:"skillCode,omitempty" xml:"skillCode,omitempty"`
	// The type of the reference segment. Valid values: text: text. skill: skill.
	//
	// This parameter is required.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateSessionScanMessageRequestSegments) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanMessageRequestSegments) GoString() string {
	return s.String()
}

func (s *CreateSessionScanMessageRequestSegments) GetContent() *string {
	return s.Content
}

func (s *CreateSessionScanMessageRequestSegments) GetName() *string {
	return s.Name
}

func (s *CreateSessionScanMessageRequestSegments) GetSkillCode() *string {
	return s.SkillCode
}

func (s *CreateSessionScanMessageRequestSegments) GetType() *string {
	return s.Type
}

func (s *CreateSessionScanMessageRequestSegments) SetContent(v string) *CreateSessionScanMessageRequestSegments {
	s.Content = &v
	return s
}

func (s *CreateSessionScanMessageRequestSegments) SetName(v string) *CreateSessionScanMessageRequestSegments {
	s.Name = &v
	return s
}

func (s *CreateSessionScanMessageRequestSegments) SetSkillCode(v string) *CreateSessionScanMessageRequestSegments {
	s.SkillCode = &v
	return s
}

func (s *CreateSessionScanMessageRequestSegments) SetType(v string) *CreateSessionScanMessageRequestSegments {
	s.Type = &v
	return s
}

func (s *CreateSessionScanMessageRequestSegments) Validate() error {
	return dara.Validate(s)
}
