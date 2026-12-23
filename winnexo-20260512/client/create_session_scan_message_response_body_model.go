// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSessionScanMessageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAssistantMessageId(v string) *CreateSessionScanMessageResponseBody
	GetAssistantMessageId() *string
	SetCode(v string) *CreateSessionScanMessageResponseBody
	GetCode() *string
	SetGenerationId(v string) *CreateSessionScanMessageResponseBody
	GetGenerationId() *string
	SetGenerationStatus(v string) *CreateSessionScanMessageResponseBody
	GetGenerationStatus() *string
	SetMessage(v string) *CreateSessionScanMessageResponseBody
	GetMessage() *string
	SetPhase(v string) *CreateSessionScanMessageResponseBody
	GetPhase() *string
	SetRequestId(v string) *CreateSessionScanMessageResponseBody
	GetRequestId() *string
	SetSubmitStatus(v string) *CreateSessionScanMessageResponseBody
	GetSubmitStatus() *string
	SetTaskKey(v string) *CreateSessionScanMessageResponseBody
	GetTaskKey() *string
}

type CreateSessionScanMessageResponseBody struct {
	// The message ID of the assistant response for the current turn.
	//
	// example:
	//
	// msg-22
	AssistantMessageId *string `json:"assistantMessageId,omitempty" xml:"assistantMessageId,omitempty"`
	// The business status code. A value of 200 indicates success. A backend error code (ERR.	- or InvalidParameter.*) indicates failure.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The turn ID of the custom analysis, which is used to locate the response within the same execution.
	//
	// example:
	//
	// gen-01
	GenerationId *string `json:"generationId,omitempty" xml:"generationId,omitempty"`
	// The generation status. Valid values: QUEUED: Queued. RUNNING: Generating. SUCCESS: Successful. FAILED: Failed. CANCELLED: Canceled.
	//
	// example:
	//
	// SUCCESS
	GenerationStatus *string `json:"generationStatus,omitempty" xml:"generationStatus,omitempty"`
	// The error description. This parameter is empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The processing phase of the generation for the current turn.
	//
	// example:
	//
	// PREPARING
	Phase *string `json:"phase,omitempty" xml:"phase,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The acceptance status of the generation request. Valid values: PENDING: Pending. ACCEPTED: Accepted.
	//
	// example:
	//
	// ACCEPTED
	SubmitStatus *string `json:"submitStatus,omitempty" xml:"submitStatus,omitempty"`
	// The execution ID of a scan, which is returned by the run operation or the execution record list.
	//
	// example:
	//
	// SCAN-20261214-0123456789ab
	TaskKey *string `json:"taskKey,omitempty" xml:"taskKey,omitempty"`
}

func (s CreateSessionScanMessageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSessionScanMessageResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSessionScanMessageResponseBody) GetAssistantMessageId() *string {
	return s.AssistantMessageId
}

func (s *CreateSessionScanMessageResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateSessionScanMessageResponseBody) GetGenerationId() *string {
	return s.GenerationId
}

func (s *CreateSessionScanMessageResponseBody) GetGenerationStatus() *string {
	return s.GenerationStatus
}

func (s *CreateSessionScanMessageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateSessionScanMessageResponseBody) GetPhase() *string {
	return s.Phase
}

func (s *CreateSessionScanMessageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSessionScanMessageResponseBody) GetSubmitStatus() *string {
	return s.SubmitStatus
}

func (s *CreateSessionScanMessageResponseBody) GetTaskKey() *string {
	return s.TaskKey
}

func (s *CreateSessionScanMessageResponseBody) SetAssistantMessageId(v string) *CreateSessionScanMessageResponseBody {
	s.AssistantMessageId = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetCode(v string) *CreateSessionScanMessageResponseBody {
	s.Code = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetGenerationId(v string) *CreateSessionScanMessageResponseBody {
	s.GenerationId = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetGenerationStatus(v string) *CreateSessionScanMessageResponseBody {
	s.GenerationStatus = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetMessage(v string) *CreateSessionScanMessageResponseBody {
	s.Message = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetPhase(v string) *CreateSessionScanMessageResponseBody {
	s.Phase = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetRequestId(v string) *CreateSessionScanMessageResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetSubmitStatus(v string) *CreateSessionScanMessageResponseBody {
	s.SubmitStatus = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) SetTaskKey(v string) *CreateSessionScanMessageResponseBody {
	s.TaskKey = &v
	return s
}

func (s *CreateSessionScanMessageResponseBody) Validate() error {
	return dara.Validate(s)
}
