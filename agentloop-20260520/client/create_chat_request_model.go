// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateChatRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *CreateChatRequest
	GetAction() *string
	SetDigitalEmployeeName(v string) *CreateChatRequest
	GetDigitalEmployeeName() *string
	SetMessages(v []*CreateChatRequestMessages) *CreateChatRequest
	GetMessages() []*CreateChatRequestMessages
	SetName(v string) *CreateChatRequest
	GetName() *string
	SetThreadId(v string) *CreateChatRequest
	GetThreadId() *string
	SetVariables(v map[string]interface{}) *CreateChatRequest
	GetVariables() map[string]interface{}
}

type CreateChatRequest struct {
	// The action type. Set to create to send a new message (default), reconnect to reconnect to a running conversation, stop to stop generation, or interact to submit interaction results and continue execution.
	//
	// example:
	//
	// create
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// **[Deprecated]*	- Use name.
	//
	// example:
	//
	// agentloop_bot
	DigitalEmployeeName *string `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// The messages to be sent in this request. When the action is create, you must pass at least one user text message. For other actions, you do not need to send messages repeatedly.
	//
	// example:
	//
	// [{"role":"user","contents":[{"type":"text","value":"List the datasets in the current workspace"}]}]
	Messages []*CreateChatRequestMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// The business name of the Loopie assistant. Currently, set this parameter to agentloop_bot, which must be the same as the name used when creating the conversation.
	//
	// example:
	//
	// agentloop_bot
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The conversation ID. Required when using a global assistant.
	//
	// example:
	//
	// thread-abc123
	ThreadId *string `json:"threadId,omitempty" xml:"threadId,omitempty"`
	// The conversation variables. This parameter can be omitted for regular conversations. The server automatically uses the workspace and region bound to the conversation. If you specify agentspace or region, they must match the conversation. Otherwise, a 403 error is returned. When the action is interact, pass the interaction results serialized as a JSON string through userInteractive.
	//
	// example:
	//
	// {"agentspace":"demo-space","region":"cn-beijing"}
	Variables map[string]interface{} `json:"variables,omitempty" xml:"variables,omitempty"`
}

func (s CreateChatRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateChatRequest) GoString() string {
	return s.String()
}

func (s *CreateChatRequest) GetAction() *string {
	return s.Action
}

func (s *CreateChatRequest) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *CreateChatRequest) GetMessages() []*CreateChatRequestMessages {
	return s.Messages
}

func (s *CreateChatRequest) GetName() *string {
	return s.Name
}

func (s *CreateChatRequest) GetThreadId() *string {
	return s.ThreadId
}

func (s *CreateChatRequest) GetVariables() map[string]interface{} {
	return s.Variables
}

func (s *CreateChatRequest) SetAction(v string) *CreateChatRequest {
	s.Action = &v
	return s
}

func (s *CreateChatRequest) SetDigitalEmployeeName(v string) *CreateChatRequest {
	s.DigitalEmployeeName = &v
	return s
}

func (s *CreateChatRequest) SetMessages(v []*CreateChatRequestMessages) *CreateChatRequest {
	s.Messages = v
	return s
}

func (s *CreateChatRequest) SetName(v string) *CreateChatRequest {
	s.Name = &v
	return s
}

func (s *CreateChatRequest) SetThreadId(v string) *CreateChatRequest {
	s.ThreadId = &v
	return s
}

func (s *CreateChatRequest) SetVariables(v map[string]interface{}) *CreateChatRequest {
	s.Variables = v
	return s
}

func (s *CreateChatRequest) Validate() error {
	if s.Messages != nil {
		for _, item := range s.Messages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatRequestMessages struct {
	// The content fragments of the message.
	//
	// example:
	//
	// [{"type":"text","value":"List the datasets in the current workspace"}]
	Contents []*CreateChatRequestMessagesContents `json:"contents,omitempty" xml:"contents,omitempty" type:"Repeated"`
	// The message ID.
	//
	// example:
	//
	// msg-abc123
	MessageId *string `json:"messageId,omitempty" xml:"messageId,omitempty"`
	// The role of the sender. Set this parameter to user when sending a user message.
	//
	// example:
	//
	// user
	Role *string `json:"role,omitempty" xml:"role,omitempty"`
	// The tool information carried in the message. This parameter can be omitted for regular text conversations.
	//
	// example:
	//
	// []
	Tools []map[string]interface{} `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s CreateChatRequestMessages) String() string {
	return dara.Prettify(s)
}

func (s CreateChatRequestMessages) GoString() string {
	return s.String()
}

func (s *CreateChatRequestMessages) GetContents() []*CreateChatRequestMessagesContents {
	return s.Contents
}

func (s *CreateChatRequestMessages) GetMessageId() *string {
	return s.MessageId
}

func (s *CreateChatRequestMessages) GetRole() *string {
	return s.Role
}

func (s *CreateChatRequestMessages) GetTools() []map[string]interface{} {
	return s.Tools
}

func (s *CreateChatRequestMessages) SetContents(v []*CreateChatRequestMessagesContents) *CreateChatRequestMessages {
	s.Contents = v
	return s
}

func (s *CreateChatRequestMessages) SetMessageId(v string) *CreateChatRequestMessages {
	s.MessageId = &v
	return s
}

func (s *CreateChatRequestMessages) SetRole(v string) *CreateChatRequestMessages {
	s.Role = &v
	return s
}

func (s *CreateChatRequestMessages) SetTools(v []map[string]interface{}) *CreateChatRequestMessages {
	s.Tools = v
	return s
}

func (s *CreateChatRequestMessages) Validate() error {
	if s.Contents != nil {
		for _, item := range s.Contents {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateChatRequestMessagesContents struct {
	// The content type. Set this parameter to text when sending text.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The text entered by the user.
	//
	// example:
	//
	// List the datasets in the current workspace
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s CreateChatRequestMessagesContents) String() string {
	return dara.Prettify(s)
}

func (s CreateChatRequestMessagesContents) GoString() string {
	return s.String()
}

func (s *CreateChatRequestMessagesContents) GetType() *string {
	return s.Type
}

func (s *CreateChatRequestMessagesContents) GetValue() *string {
	return s.Value
}

func (s *CreateChatRequestMessagesContents) SetType(v string) *CreateChatRequestMessagesContents {
	s.Type = &v
	return s
}

func (s *CreateChatRequestMessagesContents) SetValue(v string) *CreateChatRequestMessagesContents {
	s.Value = &v
	return s
}

func (s *CreateChatRequestMessagesContents) Validate() error {
	return dara.Validate(s)
}
