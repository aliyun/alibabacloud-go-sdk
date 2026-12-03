// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRespondAgentActionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *RespondAgentActionResponseBodyData) *RespondAgentActionResponseBody
	GetData() *RespondAgentActionResponseBodyData
	SetErrorCode(v string) *RespondAgentActionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *RespondAgentActionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *RespondAgentActionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *RespondAgentActionResponseBody
	GetRequestId() *string
}

type RespondAgentActionResponseBody struct {
	// The response result.
	Data *RespondAgentActionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This field is not returned if the call is successful. If the call fails, a specific error code is returned to help locate the cause of the error.
	//
	// example:
	//
	// InvalidParameter
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. This field is not returned if the call is successful. If the call fails, a human-readable error description is returned.
	//
	// example:
	//
	// The specified parameter is invalid.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The business status code. This field is not returned if the call is successful. If the call fails, the corresponding HTTP error code is returned, such as 400, 403, 404, or 500.
	//
	// example:
	//
	// 400
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID, which uniquely identifies the request and can be used for troubleshooting and log correlation.
	//
	// example:
	//
	// A3F5B7C9-1D2E-4F6A-8B9C-0D1E2F3A4B5C
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s RespondAgentActionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RespondAgentActionResponseBody) GoString() string {
	return s.String()
}

func (s *RespondAgentActionResponseBody) GetData() *RespondAgentActionResponseBodyData {
	return s.Data
}

func (s *RespondAgentActionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *RespondAgentActionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *RespondAgentActionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *RespondAgentActionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RespondAgentActionResponseBody) SetData(v *RespondAgentActionResponseBodyData) *RespondAgentActionResponseBody {
	s.Data = v
	return s
}

func (s *RespondAgentActionResponseBody) SetErrorCode(v string) *RespondAgentActionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *RespondAgentActionResponseBody) SetErrorMsg(v string) *RespondAgentActionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *RespondAgentActionResponseBody) SetHttpCode(v int32) *RespondAgentActionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *RespondAgentActionResponseBody) SetRequestId(v string) *RespondAgentActionResponseBody {
	s.RequestId = &v
	return s
}

func (s *RespondAgentActionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RespondAgentActionResponseBodyData struct {
	// The ID of the responded action.
	//
	// example:
	//
	// exec:01J5ZKQ8M7N2P4R6T8V0W2X4Y6
	ActionId *string `json:"actionId,omitempty" xml:"actionId,omitempty"`
	// The action category. Valid values: exec, plugin, and question.
	//
	// example:
	//
	// exec
	ApprovalKind *string `json:"approvalKind,omitempty" xml:"approvalKind,omitempty"`
	// The conversation ID.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// The effective decision. For approval actions, the value is allow-once or deny. For question actions, the value is resolved.
	//
	// example:
	//
	// allow-once
	Decision *string `json:"decision,omitempty" xml:"decision,omitempty"`
	// The detailed result of the action processing. If the response fails, this field contains the failure reason. Examples include empty_answer (no answer is provided for a question action) and unsupported_decision (the approval decision is not accepted, and allowedDecisions is returned to list the valid values).
	Response *RespondAgentActionResponseBodyDataResponse `json:"response,omitempty" xml:"response,omitempty" type:"Struct"`
	// The agent run ID to which the action belongs. If no run is associated, an empty string is returned.
	//
	// example:
	//
	// 9f8e7d6c5b4a39281706f5e4d3c2b1a0
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// Indicates whether the action was successfully responded to.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s RespondAgentActionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s RespondAgentActionResponseBodyData) GoString() string {
	return s.String()
}

func (s *RespondAgentActionResponseBodyData) GetActionId() *string {
	return s.ActionId
}

func (s *RespondAgentActionResponseBodyData) GetApprovalKind() *string {
	return s.ApprovalKind
}

func (s *RespondAgentActionResponseBodyData) GetConversationId() *string {
	return s.ConversationId
}

func (s *RespondAgentActionResponseBodyData) GetDecision() *string {
	return s.Decision
}

func (s *RespondAgentActionResponseBodyData) GetResponse() *RespondAgentActionResponseBodyDataResponse {
	return s.Response
}

func (s *RespondAgentActionResponseBodyData) GetRunId() *string {
	return s.RunId
}

func (s *RespondAgentActionResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *RespondAgentActionResponseBodyData) SetActionId(v string) *RespondAgentActionResponseBodyData {
	s.ActionId = &v
	return s
}

func (s *RespondAgentActionResponseBodyData) SetApprovalKind(v string) *RespondAgentActionResponseBodyData {
	s.ApprovalKind = &v
	return s
}

func (s *RespondAgentActionResponseBodyData) SetConversationId(v string) *RespondAgentActionResponseBodyData {
	s.ConversationId = &v
	return s
}

func (s *RespondAgentActionResponseBodyData) SetDecision(v string) *RespondAgentActionResponseBodyData {
	s.Decision = &v
	return s
}

func (s *RespondAgentActionResponseBodyData) SetResponse(v *RespondAgentActionResponseBodyDataResponse) *RespondAgentActionResponseBodyData {
	s.Response = v
	return s
}

func (s *RespondAgentActionResponseBodyData) SetRunId(v string) *RespondAgentActionResponseBodyData {
	s.RunId = &v
	return s
}

func (s *RespondAgentActionResponseBodyData) SetSuccess(v bool) *RespondAgentActionResponseBodyData {
	s.Success = &v
	return s
}

func (s *RespondAgentActionResponseBodyData) Validate() error {
	if s.Response != nil {
		if err := s.Response.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type RespondAgentActionResponseBodyDataResponse struct {
	// The action ID.
	//
	// example:
	//
	// exec:01J5ZKQ8M7N2P4R6T8V0W2X4Y6
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The failure reason. For example, empty_answer indicates that no option or text answer was provided for a question action, and unsupported_decision indicates that the approval decision is not within the accepted range.
	//
	// example:
	//
	// empty_answer
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The action processing status, such as resolved.
	//
	// example:
	//
	// resolved
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s RespondAgentActionResponseBodyDataResponse) String() string {
	return dara.Prettify(s)
}

func (s RespondAgentActionResponseBodyDataResponse) GoString() string {
	return s.String()
}

func (s *RespondAgentActionResponseBodyDataResponse) GetId() *string {
	return s.Id
}

func (s *RespondAgentActionResponseBodyDataResponse) GetReason() *string {
	return s.Reason
}

func (s *RespondAgentActionResponseBodyDataResponse) GetStatus() *string {
	return s.Status
}

func (s *RespondAgentActionResponseBodyDataResponse) SetId(v string) *RespondAgentActionResponseBodyDataResponse {
	s.Id = &v
	return s
}

func (s *RespondAgentActionResponseBodyDataResponse) SetReason(v string) *RespondAgentActionResponseBodyDataResponse {
	s.Reason = &v
	return s
}

func (s *RespondAgentActionResponseBodyDataResponse) SetStatus(v string) *RespondAgentActionResponseBodyDataResponse {
	s.Status = &v
	return s
}

func (s *RespondAgentActionResponseBodyDataResponse) Validate() error {
	return dara.Validate(s)
}
