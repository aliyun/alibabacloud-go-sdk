// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSessionScanMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBlockedReason(v string) *ListSessionScanMessagesResponseBody
	GetBlockedReason() *string
	SetCanContinue(v bool) *ListSessionScanMessagesResponseBody
	GetCanContinue() *bool
	SetCode(v string) *ListSessionScanMessagesResponseBody
	GetCode() *string
	SetHasMore(v bool) *ListSessionScanMessagesResponseBody
	GetHasMore() *bool
	SetInitialAssistantMessageId(v string) *ListSessionScanMessagesResponseBody
	GetInitialAssistantMessageId() *string
	SetItems(v []*ListSessionScanMessagesResponseBodyItems) *ListSessionScanMessagesResponseBody
	GetItems() []*ListSessionScanMessagesResponseBodyItems
	SetMessage(v string) *ListSessionScanMessagesResponseBody
	GetMessage() *string
	SetNextBeforeFailedGenerationId(v string) *ListSessionScanMessagesResponseBody
	GetNextBeforeFailedGenerationId() *string
	SetNextBeforeMessageId(v string) *ListSessionScanMessagesResponseBody
	GetNextBeforeMessageId() *string
	SetRequestId(v string) *ListSessionScanMessagesResponseBody
	GetRequestId() *string
	SetUnacceptedGenerations(v []*ListSessionScanMessagesResponseBodyUnacceptedGenerations) *ListSessionScanMessagesResponseBody
	GetUnacceptedGenerations() []*ListSessionScanMessagesResponseBodyUnacceptedGenerations
}

type ListSessionScanMessagesResponseBody struct {
	// The identifier of the reason why the operation cannot be performed currently. This parameter is empty if the operation can be performed.
	//
	// example:
	//
	// ANALYSIS_RESULT_NOT_READY
	BlockedReason *string `json:"blockedReason,omitempty" xml:"blockedReason,omitempty"`
	// Specifies whether the current execution allows a new round of follow-up questions. The value is always false for semantic optimization.
	//
	// example:
	//
	// true
	CanContinue *bool `json:"canContinue,omitempty" xml:"canContinue,omitempty"`
	// The business status code. A value of 200 indicates success. A backend error code such as ERR.	- or InvalidParameter.	- indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// Specifies whether there are earlier messages.
	//
	// example:
	//
	// false
	HasMore *bool `json:"hasMore,omitempty" xml:"hasMore,omitempty"`
	// The initial report message ID of the current execution.
	//
	// example:
	//
	// msg-01
	InitialAssistantMessageId *string `json:"initialAssistantMessageId,omitempty" xml:"initialAssistantMessageId,omitempty"`
	// The list of result messages on the current page.
	//
	// example:
	//
	// [{"messageId":"msg-22","role":"assistant","content":"Summarize reasons by position","status":"COMPLETED","createdAt":"2026-12-14T01:00:00Z"}]
	Items []*ListSessionScanMessagesResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The error description. This parameter is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The cursor used to retrieve earlier failed turns.
	//
	// example:
	//
	// gen-03
	NextBeforeFailedGenerationId *string `json:"nextBeforeFailedGenerationId,omitempty" xml:"nextBeforeFailedGenerationId,omitempty"`
	// The cursor used to retrieve earlier messages.
	//
	// example:
	//
	// msg-21
	NextBeforeMessageId *string `json:"nextBeforeMessageId,omitempty" xml:"nextBeforeMessageId,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The failed turns that are not accepted by the generation service.
	//
	// example:
	//
	// [{"generationId":"gen-01","assistantMessageId":"msg-22","generationStatus":"SUCCESS","submitStatus":"ACCEPTED"}]
	UnacceptedGenerations []*ListSessionScanMessagesResponseBodyUnacceptedGenerations `json:"unacceptedGenerations,omitempty" xml:"unacceptedGenerations,omitempty" type:"Repeated"`
}

func (s ListSessionScanMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesResponseBody) GetBlockedReason() *string {
	return s.BlockedReason
}

func (s *ListSessionScanMessagesResponseBody) GetCanContinue() *bool {
	return s.CanContinue
}

func (s *ListSessionScanMessagesResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListSessionScanMessagesResponseBody) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListSessionScanMessagesResponseBody) GetInitialAssistantMessageId() *string {
	return s.InitialAssistantMessageId
}

func (s *ListSessionScanMessagesResponseBody) GetItems() []*ListSessionScanMessagesResponseBodyItems {
	return s.Items
}

func (s *ListSessionScanMessagesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSessionScanMessagesResponseBody) GetNextBeforeFailedGenerationId() *string {
	return s.NextBeforeFailedGenerationId
}

func (s *ListSessionScanMessagesResponseBody) GetNextBeforeMessageId() *string {
	return s.NextBeforeMessageId
}

func (s *ListSessionScanMessagesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSessionScanMessagesResponseBody) GetUnacceptedGenerations() []*ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	return s.UnacceptedGenerations
}

func (s *ListSessionScanMessagesResponseBody) SetBlockedReason(v string) *ListSessionScanMessagesResponseBody {
	s.BlockedReason = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetCanContinue(v bool) *ListSessionScanMessagesResponseBody {
	s.CanContinue = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetCode(v string) *ListSessionScanMessagesResponseBody {
	s.Code = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetHasMore(v bool) *ListSessionScanMessagesResponseBody {
	s.HasMore = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetInitialAssistantMessageId(v string) *ListSessionScanMessagesResponseBody {
	s.InitialAssistantMessageId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetItems(v []*ListSessionScanMessagesResponseBodyItems) *ListSessionScanMessagesResponseBody {
	s.Items = v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetMessage(v string) *ListSessionScanMessagesResponseBody {
	s.Message = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetNextBeforeFailedGenerationId(v string) *ListSessionScanMessagesResponseBody {
	s.NextBeforeFailedGenerationId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetNextBeforeMessageId(v string) *ListSessionScanMessagesResponseBody {
	s.NextBeforeMessageId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetRequestId(v string) *ListSessionScanMessagesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBody) SetUnacceptedGenerations(v []*ListSessionScanMessagesResponseBodyUnacceptedGenerations) *ListSessionScanMessagesResponseBody {
	s.UnacceptedGenerations = v
	return s
}

func (s *ListSessionScanMessagesResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.UnacceptedGenerations != nil {
		for _, item := range s.UnacceptedGenerations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSessionScanMessagesResponseBodyItems struct {
	// The text content. The value cannot be empty and can contain up to 20,000 characters.
	//
	// example:
	//
	// Summarize reasons by position
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The time when the record was created. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-14T01:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The candidates and source turn returned when the user is required to select a skill.
	//
	// example:
	//
	// {"sourceTurnId":"gen-01","candidates":[{"skillCode":"sales-report","displayName":"Sales report"}]}
	CreditConfirmation *ListSessionScanMessagesResponseBodyItemsCreditConfirmation `json:"creditConfirmation,omitempty" xml:"creditConfirmation,omitempty" type:"Struct"`
	// The turn ID of the custom analysis, which is used to locate the answer within the same execution.
	//
	// example:
	//
	// gen-01
	GenerationId *string `json:"generationId,omitempty" xml:"generationId,omitempty"`
	// The message ID.
	//
	// example:
	//
	// msg-22
	MessageId *string `json:"messageId,omitempty" xml:"messageId,omitempty"`
	// The message role. A value of user indicates the questioner, and assistant indicates the assistant.
	//
	// example:
	//
	// assistant
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The message status. A value of COMPLETED indicates that the message is completed.
	//
	// example:
	//
	// COMPLETED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListSessionScanMessagesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesResponseBodyItems) GetContent() *string {
	return s.Content
}

func (s *ListSessionScanMessagesResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListSessionScanMessagesResponseBodyItems) GetCreditConfirmation() *ListSessionScanMessagesResponseBodyItemsCreditConfirmation {
	return s.CreditConfirmation
}

func (s *ListSessionScanMessagesResponseBodyItems) GetGenerationId() *string {
	return s.GenerationId
}

func (s *ListSessionScanMessagesResponseBodyItems) GetMessageId() *string {
	return s.MessageId
}

func (s *ListSessionScanMessagesResponseBodyItems) GetRole() *string {
	return s.Role
}

func (s *ListSessionScanMessagesResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListSessionScanMessagesResponseBodyItems) SetContent(v string) *ListSessionScanMessagesResponseBodyItems {
	s.Content = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) SetCreatedAt(v string) *ListSessionScanMessagesResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) SetCreditConfirmation(v *ListSessionScanMessagesResponseBodyItemsCreditConfirmation) *ListSessionScanMessagesResponseBodyItems {
	s.CreditConfirmation = v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) SetGenerationId(v string) *ListSessionScanMessagesResponseBodyItems {
	s.GenerationId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) SetMessageId(v string) *ListSessionScanMessagesResponseBodyItems {
	s.MessageId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) SetRole(v string) *ListSessionScanMessagesResponseBodyItems {
	s.Role = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) SetStatus(v string) *ListSessionScanMessagesResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItems) Validate() error {
	if s.CreditConfirmation != nil {
		if err := s.CreditConfirmation.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSessionScanMessagesResponseBodyItemsCreditConfirmation struct {
	// The list of target skills available for selection.
	//
	// example:
	//
	// [{"skillCode":"sales-report","displayName":"Sales report"}]
	Candidates []*ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates `json:"candidates,omitempty" xml:"candidates,omitempty" type:"Repeated"`
	// The turn ID that generated the candidates, which is used as the confirmationTurnId during confirmation.
	//
	// example:
	//
	// gen-01
	SourceTurnId *string `json:"sourceTurnId,omitempty" xml:"sourceTurnId,omitempty"`
}

func (s ListSessionScanMessagesResponseBodyItemsCreditConfirmation) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesResponseBodyItemsCreditConfirmation) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmation) GetCandidates() []*ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates {
	return s.Candidates
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmation) GetSourceTurnId() *string {
	return s.SourceTurnId
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmation) SetCandidates(v []*ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) *ListSessionScanMessagesResponseBodyItemsCreditConfirmation {
	s.Candidates = v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmation) SetSourceTurnId(v string) *ListSessionScanMessagesResponseBodyItemsCreditConfirmation {
	s.SourceTurnId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmation) Validate() error {
	if s.Candidates != nil {
		for _, item := range s.Candidates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates struct {
	// The display name of the skill.
	//
	// example:
	//
	// Sales report
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// The unique code of the skill.
	//
	// example:
	//
	// sales-report
	SkillCode *string `json:"skillCode,omitempty" xml:"skillCode,omitempty"`
}

func (s ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) GetSkillCode() *string {
	return s.SkillCode
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) SetDisplayName(v string) *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates {
	s.DisplayName = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) SetSkillCode(v string) *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates {
	s.SkillCode = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyItemsCreditConfirmationCandidates) Validate() error {
	return dara.Validate(s)
}

type ListSessionScanMessagesResponseBodyUnacceptedGenerations struct {
	// The message ID of the assistant\"s answer in the current turn.
	//
	// example:
	//
	// msg-22
	AssistantMessageId *string `json:"assistantMessageId,omitempty" xml:"assistantMessageId,omitempty"`
	// The time when the record was created. The time is displayed in UTC.
	//
	// example:
	//
	// 2026-12-14T01:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The public failure reason. This parameter is empty if the generation is successful.
	//
	// example:
	//
	// Analysis materials are unavailable
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// The turn ID of the custom analysis, which is used to locate the answer within the same execution.
	//
	// example:
	//
	// gen-01
	GenerationId *string `json:"generationId,omitempty" xml:"generationId,omitempty"`
	// The generation status. Valid values: QUEUED (queued), RUNNING (generating), SUCCESS (successful), FAILED (failed), and CANCELLED (canceled).
	//
	// example:
	//
	// SUCCESS
	GenerationStatus *string `json:"generationStatus,omitempty" xml:"generationStatus,omitempty"`
	// The processing phase of the generation in the current turn.
	//
	// example:
	//
	// PREPARING
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// The original question content, which is visible only to the original questioner.
	//
	// example:
	//
	// Summarize reasons by position
	Question *string `json:"question,omitempty" xml:"question,omitempty"`
	// The acceptance status of the generation request. A value of PENDING indicates pending acceptance, and ACCEPTED indicates accepted.
	//
	// example:
	//
	// ACCEPTED
	SubmitStatus *string `json:"submitStatus,omitempty" xml:"submitStatus,omitempty"`
}

func (s ListSessionScanMessagesResponseBodyUnacceptedGenerations) String() string {
	return dara.Prettify(s)
}

func (s ListSessionScanMessagesResponseBodyUnacceptedGenerations) GoString() string {
	return s.String()
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetAssistantMessageId() *string {
	return s.AssistantMessageId
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetFailureReason() *string {
	return s.FailureReason
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetGenerationId() *string {
	return s.GenerationId
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetGenerationStatus() *string {
	return s.GenerationStatus
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetPhase() *string {
	return s.Phase
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetQuestion() *string {
	return s.Question
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) GetSubmitStatus() *string {
	return s.SubmitStatus
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetAssistantMessageId(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.AssistantMessageId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetCreatedAt(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.CreatedAt = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetFailureReason(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.FailureReason = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetGenerationId(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.GenerationId = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetGenerationStatus(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.GenerationStatus = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetPhase(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.Phase = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetQuestion(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.Question = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) SetSubmitStatus(v string) *ListSessionScanMessagesResponseBodyUnacceptedGenerations {
	s.SubmitStatus = &v
	return s
}

func (s *ListSessionScanMessagesResponseBodyUnacceptedGenerations) Validate() error {
	return dara.Validate(s)
}
