// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetYaoChiAgentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExtraInfo(v string) *GetYaoChiAgentRequest
	GetExtraInfo() *string
	SetImageKeys(v string) *GetYaoChiAgentRequest
	GetImageKeys() *string
	SetLastEventId(v int64) *GetYaoChiAgentRequest
	GetLastEventId() *int64
	SetMessages(v string) *GetYaoChiAgentRequest
	GetMessages() *string
	SetProtocol(v string) *GetYaoChiAgentRequest
	GetProtocol() *string
	SetQuery(v string) *GetYaoChiAgentRequest
	GetQuery() *string
	SetResume(v string) *GetYaoChiAgentRequest
	GetResume() *string
	SetSessionId(v string) *GetYaoChiAgentRequest
	GetSessionId() *string
	SetSource(v string) *GetYaoChiAgentRequest
	GetSource() *string
}

type GetYaoChiAgentRequest struct {
	// Optional. The additional information in JSON string format.
	//
	// example:
	//
	// {}
	ExtraInfo *string `json:"ExtraInfo,omitempty" xml:"ExtraInfo,omitempty"`
	// Optional. Required for multimodal interaction. The resource paths for multimodal resources, such as OSS paths. Separate multiple paths with commas (,).
	//
	// example:
	//
	// ["yaochi-agent/112xxxxx/2026-06-06/9273yyyyy/iwzzzzz.png"]
	ImageKeys *string `json:"ImageKeys,omitempty" xml:"ImageKeys,omitempty"`
	// The sequence number of the last event received by the client during a reconnection. The value must be a non-negative integer. You must include the original SessionId and QueryId, and keep the original request content unchanged.
	//
	// example:
	//
	// 12
	LastEventId *int64 `json:"LastEventId,omitempty" xml:"LastEventId,omitempty"`
	// The JSON string of the AG-UI message array. Each message contains an id and a role, and the array must contain at least one valid user message. This parameter is used only when Protocol is set to agui and is mutually exclusive with Query and Resume.
	//
	// example:
	//
	// [{"id":"u1","role":"user","content":"Hello"}]
	Messages *string `json:"Messages,omitempty" xml:"Messages,omitempty"`
	// The conversation protocol. If omitted, the original protocol is used. To use AG-UI, set this parameter to agui for every request.
	//
	// example:
	//
	// agui
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The natural language description of the query.
	//
	// example:
	//
	// Are there any issues or abnormalities with my instance rm-xxx?
	Query *string `json:"Query,omitempty" xml:"Query,omitempty"`
	// The JSON string of the AG-UI array for resuming an interaction. Pass the original SessionId, use the interruptId returned by the interrupt event, and specify the payload based on the interaction type. This parameter is mutually exclusive with Query and Messages.
	//
	// example:
	//
	// [{"interruptId":"confirmation","status":"resolved","payload":{"approved":true}}]
	Resume *string `json:"Resume,omitempty" xml:"Resume,omitempty"`
	// Optional. The session ID in UUID format. If this parameter is not specified, a new session is created. To maintain context in a conversation, use the same session ID.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-xxxxxxxxxxxx
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
	// Optional. The source cloud service. Specifies the cloud service to which the query belongs. Default value: yaochi.
	//
	// example:
	//
	// yaochi
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s GetYaoChiAgentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetYaoChiAgentRequest) GoString() string {
	return s.String()
}

func (s *GetYaoChiAgentRequest) GetExtraInfo() *string {
	return s.ExtraInfo
}

func (s *GetYaoChiAgentRequest) GetImageKeys() *string {
	return s.ImageKeys
}

func (s *GetYaoChiAgentRequest) GetLastEventId() *int64 {
	return s.LastEventId
}

func (s *GetYaoChiAgentRequest) GetMessages() *string {
	return s.Messages
}

func (s *GetYaoChiAgentRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *GetYaoChiAgentRequest) GetQuery() *string {
	return s.Query
}

func (s *GetYaoChiAgentRequest) GetResume() *string {
	return s.Resume
}

func (s *GetYaoChiAgentRequest) GetSessionId() *string {
	return s.SessionId
}

func (s *GetYaoChiAgentRequest) GetSource() *string {
	return s.Source
}

func (s *GetYaoChiAgentRequest) SetExtraInfo(v string) *GetYaoChiAgentRequest {
	s.ExtraInfo = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetImageKeys(v string) *GetYaoChiAgentRequest {
	s.ImageKeys = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetLastEventId(v int64) *GetYaoChiAgentRequest {
	s.LastEventId = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetMessages(v string) *GetYaoChiAgentRequest {
	s.Messages = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetProtocol(v string) *GetYaoChiAgentRequest {
	s.Protocol = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetQuery(v string) *GetYaoChiAgentRequest {
	s.Query = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetResume(v string) *GetYaoChiAgentRequest {
	s.Resume = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetSessionId(v string) *GetYaoChiAgentRequest {
	s.SessionId = &v
	return s
}

func (s *GetYaoChiAgentRequest) SetSource(v string) *GetYaoChiAgentRequest {
	s.Source = &v
	return s
}

func (s *GetYaoChiAgentRequest) Validate() error {
	return dara.Validate(s)
}
