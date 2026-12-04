// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDebugBeginDialogueRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCalledNumber(v string) *DebugBeginDialogueRequest
	GetCalledNumber() *string
	SetCallingNumber(v string) *DebugBeginDialogueRequest
	GetCallingNumber() *string
	SetConversationId(v string) *DebugBeginDialogueRequest
	GetConversationId() *string
	SetInitialContext(v string) *DebugBeginDialogueRequest
	GetInitialContext() *string
	SetInstanceId(v string) *DebugBeginDialogueRequest
	GetInstanceId() *string
	SetShouldUseSandBox(v bool) *DebugBeginDialogueRequest
	GetShouldUseSandBox() *bool
}

type DebugBeginDialogueRequest struct {
	// The called number.
	//
	// example:
	//
	// 10086
	CalledNumber *string `json:"CalledNumber,omitempty" xml:"CalledNumber,omitempty"`
	// The calling number.
	//
	// This parameter is required.
	//
	// example:
	//
	// 135815*****
	CallingNumber *string `json:"CallingNumber,omitempty" xml:"CallingNumber,omitempty"`
	// The session ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8a503680-815d-473e-a9b0-e010f47a64d2
	ConversationId *string `json:"ConversationId,omitempty" xml:"ConversationId,omitempty"`
	// The session information.
	//
	// example:
	//
	// {}
	InitialContext *string `json:"InitialContext,omitempty" xml:"InitialContext,omitempty"`
	// The scenario ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 8a9bdaa895a748528a15b50c281e6474
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// Specifies whether to use sandbox mode.
	//
	// example:
	//
	// true
	ShouldUseSandBox *bool `json:"ShouldUseSandBox,omitempty" xml:"ShouldUseSandBox,omitempty"`
}

func (s DebugBeginDialogueRequest) String() string {
	return dara.Prettify(s)
}

func (s DebugBeginDialogueRequest) GoString() string {
	return s.String()
}

func (s *DebugBeginDialogueRequest) GetCalledNumber() *string {
	return s.CalledNumber
}

func (s *DebugBeginDialogueRequest) GetCallingNumber() *string {
	return s.CallingNumber
}

func (s *DebugBeginDialogueRequest) GetConversationId() *string {
	return s.ConversationId
}

func (s *DebugBeginDialogueRequest) GetInitialContext() *string {
	return s.InitialContext
}

func (s *DebugBeginDialogueRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DebugBeginDialogueRequest) GetShouldUseSandBox() *bool {
	return s.ShouldUseSandBox
}

func (s *DebugBeginDialogueRequest) SetCalledNumber(v string) *DebugBeginDialogueRequest {
	s.CalledNumber = &v
	return s
}

func (s *DebugBeginDialogueRequest) SetCallingNumber(v string) *DebugBeginDialogueRequest {
	s.CallingNumber = &v
	return s
}

func (s *DebugBeginDialogueRequest) SetConversationId(v string) *DebugBeginDialogueRequest {
	s.ConversationId = &v
	return s
}

func (s *DebugBeginDialogueRequest) SetInitialContext(v string) *DebugBeginDialogueRequest {
	s.InitialContext = &v
	return s
}

func (s *DebugBeginDialogueRequest) SetInstanceId(v string) *DebugBeginDialogueRequest {
	s.InstanceId = &v
	return s
}

func (s *DebugBeginDialogueRequest) SetShouldUseSandBox(v bool) *DebugBeginDialogueRequest {
	s.ShouldUseSandBox = &v
	return s
}

func (s *DebugBeginDialogueRequest) Validate() error {
	return dara.Validate(s)
}
