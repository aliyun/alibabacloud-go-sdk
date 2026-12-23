// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionScanResultResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAsOf(v string) *GetSessionScanResultResponseBody
	GetAsOf() *string
	SetAssistantMessageId(v string) *GetSessionScanResultResponseBody
	GetAssistantMessageId() *string
	SetBlockedReason(v string) *GetSessionScanResultResponseBody
	GetBlockedReason() *string
	SetCanContinue(v bool) *GetSessionScanResultResponseBody
	GetCanContinue() *bool
	SetCode(v string) *GetSessionScanResultResponseBody
	GetCode() *string
	SetContent(v string) *GetSessionScanResultResponseBody
	GetContent() *string
	SetCreditConfirmation(v *GetSessionScanResultResponseBodyCreditConfirmation) *GetSessionScanResultResponseBody
	GetCreditConfirmation() *GetSessionScanResultResponseBodyCreditConfirmation
	SetFailureReason(v string) *GetSessionScanResultResponseBody
	GetFailureReason() *string
	SetGenerationId(v string) *GetSessionScanResultResponseBody
	GetGenerationId() *string
	SetGenerationStatus(v string) *GetSessionScanResultResponseBody
	GetGenerationStatus() *string
	SetItems(v []*GetSessionScanResultResponseBodyItems) *GetSessionScanResultResponseBody
	GetItems() []*GetSessionScanResultResponseBodyItems
	SetMessage(v string) *GetSessionScanResultResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *GetSessionScanResultResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *GetSessionScanResultResponseBody
	GetPageSize() *int32
	SetPartial(v bool) *GetSessionScanResultResponseBody
	GetPartial() *bool
	SetReady(v bool) *GetSessionScanResultResponseBody
	GetReady() *bool
	SetRequestId(v string) *GetSessionScanResultResponseBody
	GetRequestId() *string
	SetResultKind(v string) *GetSessionScanResultResponseBody
	GetResultKind() *string
	SetStatus(v string) *GetSessionScanResultResponseBody
	GetStatus() *string
	SetTaskKey(v string) *GetSessionScanResultResponseBody
	GetTaskKey() *string
	SetTotal(v int32) *GetSessionScanResultResponseBody
	GetTotal() *int32
}

type GetSessionScanResultResponseBody struct {
	// The query time for the suggestion handling status, in UTC.
	//
	// example:
	//
	// 2026-12-14T01:10:00Z
	AsOf *string `json:"asOf,omitempty" xml:"asOf,omitempty"`
	// The message ID of the assistant\"s response in the current turn.
	//
	// example:
	//
	// msg-22
	AssistantMessageId *string `json:"assistantMessageId,omitempty" xml:"assistantMessageId,omitempty"`
	// The identifier for the reason why the operation cannot be executed currently. This field is empty if the operation can be executed.
	//
	// example:
	//
	// ANALYSIS_RESULT_NOT_READY
	BlockedReason *string `json:"blockedReason,omitempty" xml:"blockedReason,omitempty"`
	// Indicates whether the current execution allows a new follow-up question. This value is always false for semantic optimization.
	//
	// example:
	//
	// true
	CanContinue *bool `json:"canContinue,omitempty" xml:"canContinue,omitempty"`
	// The business status code. A value of 200 indicates success. A backend error code (ERR.	- or InvalidParameter.*) indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The text content. This field is not empty and contains a maximum of 20,000 characters.
	//
	// example:
	//
	// Summarize the reasons by position
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The candidates and source turn returned when the user is required to select a skill.
	//
	// example:
	//
	// {"sourceTurnId":"gen-01","candidates":[{"skillCode":"sales-report","displayName":"Sales report"}]}
	CreditConfirmation *GetSessionScanResultResponseBodyCreditConfirmation `json:"creditConfirmation,omitempty" xml:"creditConfirmation,omitempty" type:"Struct"`
	// The public failure reason. This field is empty if the request is successful.
	//
	// example:
	//
	// Analysis materials are unavailable
	FailureReason *string `json:"failureReason,omitempty" xml:"failureReason,omitempty"`
	// The turn ID for custom analysis, used to locate the response within the same execution.
	//
	// example:
	//
	// gen-01
	GenerationId *string `json:"generationId,omitempty" xml:"generationId,omitempty"`
	// The generation status. Valid values:
	//
	// - QUEUED: Queued.
	//
	// - RUNNING: Running.
	//
	// - SUCCESS: Successful.
	//
	// - FAILED: Failed.
	//
	// - CANCELLED: Canceled.
	//
	// example:
	//
	// SUCCESS
	GenerationStatus *string `json:"generationStatus,omitempty" xml:"generationStatus,omitempty"`
	// The list of currently readable semantic suggestions.
	//
	// example:
	//
	// [{"suggestionId":"81","graphName":"sales","resourceName":"customer","suggestionSummary":"Supplement the statistical definition for active customers","riskLevel":"LOW","handlingStatus":"PENDING"}]
	Items []*GetSessionScanResultResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The error description. This field is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The page number. Pages start from 1. Default value: 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Indicates whether partial readable results are retained despite an unsuccessful execution.
	//
	// example:
	//
	// false
	Partial *bool `json:"partial,omitempty" xml:"partial,omitempty"`
	// Indicates whether the queried content is ready. Stop polling if the status is failed or canceled.
	//
	// example:
	//
	// true
	Ready *bool `json:"ready,omitempty" xml:"ready,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The result category. Valid values: SUGGESTIONS (semantic suggestions), REPORT (initial report), and ANSWER (response for a specified turn).
	//
	// example:
	//
	// REPORT
	ResultKind *string `json:"resultKind,omitempty" xml:"resultKind,omitempty"`
	// The scan status. Valid values:
	//
	// - QUEUED: queued
	//
	// - RUNNING: running
	//
	// - SUCCESS: successful
	//
	// - FAILED: failed
	//
	// - CANCELLED: cancelled
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The execution ID of a scan, which is returned by the run operation or the execution record list.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
	// The total number of records visible based on the current permissions and filter conditions.
	//
	// example:
	//
	// 1
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s GetSessionScanResultResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanResultResponseBody) GoString() string {
	return s.String()
}

func (s *GetSessionScanResultResponseBody) GetAsOf() *string {
	return s.AsOf
}

func (s *GetSessionScanResultResponseBody) GetAssistantMessageId() *string {
	return s.AssistantMessageId
}

func (s *GetSessionScanResultResponseBody) GetBlockedReason() *string {
	return s.BlockedReason
}

func (s *GetSessionScanResultResponseBody) GetCanContinue() *bool {
	return s.CanContinue
}

func (s *GetSessionScanResultResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetSessionScanResultResponseBody) GetContent() *string {
	return s.Content
}

func (s *GetSessionScanResultResponseBody) GetCreditConfirmation() *GetSessionScanResultResponseBodyCreditConfirmation {
	return s.CreditConfirmation
}

func (s *GetSessionScanResultResponseBody) GetFailureReason() *string {
	return s.FailureReason
}

func (s *GetSessionScanResultResponseBody) GetGenerationId() *string {
	return s.GenerationId
}

func (s *GetSessionScanResultResponseBody) GetGenerationStatus() *string {
	return s.GenerationStatus
}

func (s *GetSessionScanResultResponseBody) GetItems() []*GetSessionScanResultResponseBodyItems {
	return s.Items
}

func (s *GetSessionScanResultResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetSessionScanResultResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *GetSessionScanResultResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetSessionScanResultResponseBody) GetPartial() *bool {
	return s.Partial
}

func (s *GetSessionScanResultResponseBody) GetReady() *bool {
	return s.Ready
}

func (s *GetSessionScanResultResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSessionScanResultResponseBody) GetResultKind() *string {
	return s.ResultKind
}

func (s *GetSessionScanResultResponseBody) GetStatus() *string {
	return s.Status
}

func (s *GetSessionScanResultResponseBody) GetTaskKey() *string {
	return s.TaskKey
}

func (s *GetSessionScanResultResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *GetSessionScanResultResponseBody) SetAsOf(v string) *GetSessionScanResultResponseBody {
	s.AsOf = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetAssistantMessageId(v string) *GetSessionScanResultResponseBody {
	s.AssistantMessageId = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetBlockedReason(v string) *GetSessionScanResultResponseBody {
	s.BlockedReason = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetCanContinue(v bool) *GetSessionScanResultResponseBody {
	s.CanContinue = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetCode(v string) *GetSessionScanResultResponseBody {
	s.Code = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetContent(v string) *GetSessionScanResultResponseBody {
	s.Content = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetCreditConfirmation(v *GetSessionScanResultResponseBodyCreditConfirmation) *GetSessionScanResultResponseBody {
	s.CreditConfirmation = v
	return s
}

func (s *GetSessionScanResultResponseBody) SetFailureReason(v string) *GetSessionScanResultResponseBody {
	s.FailureReason = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetGenerationId(v string) *GetSessionScanResultResponseBody {
	s.GenerationId = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetGenerationStatus(v string) *GetSessionScanResultResponseBody {
	s.GenerationStatus = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetItems(v []*GetSessionScanResultResponseBodyItems) *GetSessionScanResultResponseBody {
	s.Items = v
	return s
}

func (s *GetSessionScanResultResponseBody) SetMessage(v string) *GetSessionScanResultResponseBody {
	s.Message = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetPageNumber(v int32) *GetSessionScanResultResponseBody {
	s.PageNumber = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetPageSize(v int32) *GetSessionScanResultResponseBody {
	s.PageSize = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetPartial(v bool) *GetSessionScanResultResponseBody {
	s.Partial = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetReady(v bool) *GetSessionScanResultResponseBody {
	s.Ready = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetRequestId(v string) *GetSessionScanResultResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetResultKind(v string) *GetSessionScanResultResponseBody {
	s.ResultKind = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetStatus(v string) *GetSessionScanResultResponseBody {
	s.Status = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetTaskKey(v string) *GetSessionScanResultResponseBody {
	s.TaskKey = &v
	return s
}

func (s *GetSessionScanResultResponseBody) SetTotal(v int32) *GetSessionScanResultResponseBody {
	s.Total = &v
	return s
}

func (s *GetSessionScanResultResponseBody) Validate() error {
	if s.CreditConfirmation != nil {
		if err := s.CreditConfirmation.Validate(); err != nil {
			return err
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetSessionScanResultResponseBodyCreditConfirmation struct {
	// The list of target skills available for selection.
	//
	// example:
	//
	// [{"skillCode":"sales-report","displayName":"Sales report"}]
	Candidates []*GetSessionScanResultResponseBodyCreditConfirmationCandidates `json:"candidates,omitempty" xml:"candidates,omitempty" type:"Repeated"`
	// The turn ID that generated the candidates, used as the confirmationTurnId during confirmation.
	//
	// example:
	//
	// gen-01
	SourceTurnId *string `json:"sourceTurnId,omitempty" xml:"sourceTurnId,omitempty"`
}

func (s GetSessionScanResultResponseBodyCreditConfirmation) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanResultResponseBodyCreditConfirmation) GoString() string {
	return s.String()
}

func (s *GetSessionScanResultResponseBodyCreditConfirmation) GetCandidates() []*GetSessionScanResultResponseBodyCreditConfirmationCandidates {
	return s.Candidates
}

func (s *GetSessionScanResultResponseBodyCreditConfirmation) GetSourceTurnId() *string {
	return s.SourceTurnId
}

func (s *GetSessionScanResultResponseBodyCreditConfirmation) SetCandidates(v []*GetSessionScanResultResponseBodyCreditConfirmationCandidates) *GetSessionScanResultResponseBodyCreditConfirmation {
	s.Candidates = v
	return s
}

func (s *GetSessionScanResultResponseBodyCreditConfirmation) SetSourceTurnId(v string) *GetSessionScanResultResponseBodyCreditConfirmation {
	s.SourceTurnId = &v
	return s
}

func (s *GetSessionScanResultResponseBodyCreditConfirmation) Validate() error {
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

type GetSessionScanResultResponseBodyCreditConfirmationCandidates struct {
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

func (s GetSessionScanResultResponseBodyCreditConfirmationCandidates) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanResultResponseBodyCreditConfirmationCandidates) GoString() string {
	return s.String()
}

func (s *GetSessionScanResultResponseBodyCreditConfirmationCandidates) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetSessionScanResultResponseBodyCreditConfirmationCandidates) GetSkillCode() *string {
	return s.SkillCode
}

func (s *GetSessionScanResultResponseBodyCreditConfirmationCandidates) SetDisplayName(v string) *GetSessionScanResultResponseBodyCreditConfirmationCandidates {
	s.DisplayName = &v
	return s
}

func (s *GetSessionScanResultResponseBodyCreditConfirmationCandidates) SetSkillCode(v string) *GetSessionScanResultResponseBodyCreditConfirmationCandidates {
	s.SkillCode = &v
	return s
}

func (s *GetSessionScanResultResponseBodyCreditConfirmationCandidates) Validate() error {
	return dara.Validate(s)
}

type GetSessionScanResultResponseBodyItems struct {
	// The technical name of the graph associated with the analysis.
	//
	// example:
	//
	// sales
	GraphName *string `json:"graphName,omitempty" xml:"graphName,omitempty"`
	// The handling status of the suggestion at the time of the query.
	//
	// example:
	//
	// PENDING
	HandlingStatus *string `json:"handlingStatus,omitempty" xml:"handlingStatus,omitempty"`
	// The technical name of the resource targeted by the suggestion.
	//
	// example:
	//
	// customer
	ResourceName *string `json:"resourceName,omitempty" xml:"resourceName,omitempty"`
	// The risk level of the suggestion. Valid values: LOW, MEDIUM, and HIGH.
	//
	// example:
	//
	// LOW
	RiskLevel *string `json:"riskLevel,omitempty" xml:"riskLevel,omitempty"`
	// The ID of the readable optimization suggestions associated with this execute.
	//
	// example:
	//
	// 81
	SuggestionId *string `json:"suggestionId,omitempty" xml:"suggestionId,omitempty"`
	// The content summary of the optimization suggestions.
	//
	// example:
	//
	// Supplement the statistical definition for active customers
	SuggestionSummary *string `json:"suggestionSummary,omitempty" xml:"suggestionSummary,omitempty"`
}

func (s GetSessionScanResultResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s GetSessionScanResultResponseBodyItems) GoString() string {
	return s.String()
}

func (s *GetSessionScanResultResponseBodyItems) GetGraphName() *string {
	return s.GraphName
}

func (s *GetSessionScanResultResponseBodyItems) GetHandlingStatus() *string {
	return s.HandlingStatus
}

func (s *GetSessionScanResultResponseBodyItems) GetResourceName() *string {
	return s.ResourceName
}

func (s *GetSessionScanResultResponseBodyItems) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *GetSessionScanResultResponseBodyItems) GetSuggestionId() *string {
	return s.SuggestionId
}

func (s *GetSessionScanResultResponseBodyItems) GetSuggestionSummary() *string {
	return s.SuggestionSummary
}

func (s *GetSessionScanResultResponseBodyItems) SetGraphName(v string) *GetSessionScanResultResponseBodyItems {
	s.GraphName = &v
	return s
}

func (s *GetSessionScanResultResponseBodyItems) SetHandlingStatus(v string) *GetSessionScanResultResponseBodyItems {
	s.HandlingStatus = &v
	return s
}

func (s *GetSessionScanResultResponseBodyItems) SetResourceName(v string) *GetSessionScanResultResponseBodyItems {
	s.ResourceName = &v
	return s
}

func (s *GetSessionScanResultResponseBodyItems) SetRiskLevel(v string) *GetSessionScanResultResponseBodyItems {
	s.RiskLevel = &v
	return s
}

func (s *GetSessionScanResultResponseBodyItems) SetSuggestionId(v string) *GetSessionScanResultResponseBodyItems {
	s.SuggestionId = &v
	return s
}

func (s *GetSessionScanResultResponseBodyItems) SetSuggestionSummary(v string) *GetSessionScanResultResponseBodyItems {
	s.SuggestionSummary = &v
	return s
}

func (s *GetSessionScanResultResponseBodyItems) Validate() error {
	return dara.Validate(s)
}
