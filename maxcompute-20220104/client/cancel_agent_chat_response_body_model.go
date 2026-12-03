// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelAgentChatResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CancelAgentChatResponseBodyData) *CancelAgentChatResponseBody
	GetData() *CancelAgentChatResponseBodyData
	SetErrorCode(v string) *CancelAgentChatResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *CancelAgentChatResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *CancelAgentChatResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *CancelAgentChatResponseBody
	GetRequestId() *string
}

type CancelAgentChatResponseBody struct {
	// The cancellation result.
	Data *CancelAgentChatResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code. This field is not returned if the call is successful. If the call fails, a specific error code is returned to help identify the cause of the error.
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

func (s CancelAgentChatResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentChatResponseBody) GoString() string {
	return s.String()
}

func (s *CancelAgentChatResponseBody) GetData() *CancelAgentChatResponseBodyData {
	return s.Data
}

func (s *CancelAgentChatResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CancelAgentChatResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *CancelAgentChatResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *CancelAgentChatResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelAgentChatResponseBody) SetData(v *CancelAgentChatResponseBodyData) *CancelAgentChatResponseBody {
	s.Data = v
	return s
}

func (s *CancelAgentChatResponseBody) SetErrorCode(v string) *CancelAgentChatResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CancelAgentChatResponseBody) SetErrorMsg(v string) *CancelAgentChatResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *CancelAgentChatResponseBody) SetHttpCode(v int32) *CancelAgentChatResponseBody {
	s.HttpCode = &v
	return s
}

func (s *CancelAgentChatResponseBody) SetRequestId(v string) *CancelAgentChatResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelAgentChatResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CancelAgentChatResponseBodyData struct {
	// The conversation ID.
	//
	// example:
	//
	// 123456789012****#cn-shanghai#1ee04bea-0488-46b6-b85b-827e3cd37e55
	ConversationId *string `json:"conversationId,omitempty" xml:"conversationId,omitempty"`
	// Indicates whether the cancellation request is successfully propagated to the agent runtime.
	//
	// example:
	//
	// true
	OpenclawCancelled *string `json:"openclawCancelled,omitempty" xml:"openclawCancelled,omitempty"`
	// The reason for the cancellation failure or why no cancellation occurred. An empty string is returned if the cancellation is successful. If expectedTurnId is specified and the turn has already ended, TURN_ENDED is returned.
	//
	// example:
	//
	// TURN_ENDED
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// The ID of the canceled agent run. An empty string is returned if no active run is canceled.
	//
	// example:
	//
	// 9f8e7d6c5b4a39281706f5e4d3c2b1a0
	RunId *string `json:"runId,omitempty" xml:"runId,omitempty"`
	// Indicates whether the generation is successfully stopped.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s CancelAgentChatResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CancelAgentChatResponseBodyData) GoString() string {
	return s.String()
}

func (s *CancelAgentChatResponseBodyData) GetConversationId() *string {
	return s.ConversationId
}

func (s *CancelAgentChatResponseBodyData) GetOpenclawCancelled() *string {
	return s.OpenclawCancelled
}

func (s *CancelAgentChatResponseBodyData) GetReason() *string {
	return s.Reason
}

func (s *CancelAgentChatResponseBodyData) GetRunId() *string {
	return s.RunId
}

func (s *CancelAgentChatResponseBodyData) GetSuccess() *bool {
	return s.Success
}

func (s *CancelAgentChatResponseBodyData) SetConversationId(v string) *CancelAgentChatResponseBodyData {
	s.ConversationId = &v
	return s
}

func (s *CancelAgentChatResponseBodyData) SetOpenclawCancelled(v string) *CancelAgentChatResponseBodyData {
	s.OpenclawCancelled = &v
	return s
}

func (s *CancelAgentChatResponseBodyData) SetReason(v string) *CancelAgentChatResponseBodyData {
	s.Reason = &v
	return s
}

func (s *CancelAgentChatResponseBodyData) SetRunId(v string) *CancelAgentChatResponseBodyData {
	s.RunId = &v
	return s
}

func (s *CancelAgentChatResponseBodyData) SetSuccess(v bool) *CancelAgentChatResponseBodyData {
	s.Success = &v
	return s
}

func (s *CancelAgentChatResponseBodyData) Validate() error {
	return dara.Validate(s)
}
