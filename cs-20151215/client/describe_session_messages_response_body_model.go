// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSessionMessagesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessages(v []*DescribeSessionMessagesResponseBodyMessages) *DescribeSessionMessagesResponseBody
	GetMessages() []*DescribeSessionMessagesResponseBodyMessages
	SetNextToken(v string) *DescribeSessionMessagesResponseBody
	GetNextToken() *string
	SetSessionId(v string) *DescribeSessionMessagesResponseBody
	GetSessionId() *string
}

type DescribeSessionMessagesResponseBody struct {
	// The list of messages. An empty array is returned if no visible messages exist.
	Messages []*DescribeSessionMessagesResponseBodyMessages `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// The pagination token used to query earlier messages. If this field is empty or not returned, no earlier messages exist.
	//
	// example:
	//
	// eyJpZCI6MTAwfQ==
	NextToken *string `json:"next_token,omitempty" xml:"next_token,omitempty"`
	// The session ID, which is the same as the SessionID in the request.
	//
	// example:
	//
	// 3ab93bc4c0f842f18f12db2ea11cbfa7
	SessionId *string `json:"session_id,omitempty" xml:"session_id,omitempty"`
}

func (s DescribeSessionMessagesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSessionMessagesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSessionMessagesResponseBody) GetMessages() []*DescribeSessionMessagesResponseBodyMessages {
	return s.Messages
}

func (s *DescribeSessionMessagesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribeSessionMessagesResponseBody) GetSessionId() *string {
	return s.SessionId
}

func (s *DescribeSessionMessagesResponseBody) SetMessages(v []*DescribeSessionMessagesResponseBodyMessages) *DescribeSessionMessagesResponseBody {
	s.Messages = v
	return s
}

func (s *DescribeSessionMessagesResponseBody) SetNextToken(v string) *DescribeSessionMessagesResponseBody {
	s.NextToken = &v
	return s
}

func (s *DescribeSessionMessagesResponseBody) SetSessionId(v string) *DescribeSessionMessagesResponseBody {
	s.SessionId = &v
	return s
}

func (s *DescribeSessionMessagesResponseBody) Validate() error {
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

type DescribeSessionMessagesResponseBodyMessages struct {
	// The tool calling parameters, returned as a string. This field may be empty if no tool is invoked or the parameters are invisible.
	//
	// example:
	//
	// {"name":"example"}
	Arguments *string `json:"arguments,omitempty" xml:"arguments,omitempty"`
	// The message body. The content of a tool message may be truncated or hidden.
	//
	// example:
	//
	// The cluster status is normal
	Content *string `json:"content,omitempty" xml:"content,omitempty"`
	// The message ID.
	//
	// example:
	//
	// a3686822-1141-46aa-a6ef-3890894b3ae3
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The reasoning content in the assistant message. This field is empty if no reasoning content is provided.
	//
	// example:
	//
	// The cluster status must be confirmed first
	ReasoningContent *string `json:"reasoning_content,omitempty" xml:"reasoning_content,omitempty"`
	// The tool name. This field may be empty for non-tool messages.
	//
	// example:
	//
	// skill
	ToolName *string `json:"tool_name,omitempty" xml:"tool_name,omitempty"`
	// The type of the historical message. A value of human indicates a user message, ai indicates an assistant message, and tool indicates a tool message. The values of this field differ from those of the role field in the messages parameter of the InvokeAgent request.
	//
	// example:
	//
	// ai
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s DescribeSessionMessagesResponseBodyMessages) String() string {
	return dara.Prettify(s)
}

func (s DescribeSessionMessagesResponseBodyMessages) GoString() string {
	return s.String()
}

func (s *DescribeSessionMessagesResponseBodyMessages) GetArguments() *string {
	return s.Arguments
}

func (s *DescribeSessionMessagesResponseBodyMessages) GetContent() *string {
	return s.Content
}

func (s *DescribeSessionMessagesResponseBodyMessages) GetId() *string {
	return s.Id
}

func (s *DescribeSessionMessagesResponseBodyMessages) GetReasoningContent() *string {
	return s.ReasoningContent
}

func (s *DescribeSessionMessagesResponseBodyMessages) GetToolName() *string {
	return s.ToolName
}

func (s *DescribeSessionMessagesResponseBodyMessages) GetType() *string {
	return s.Type
}

func (s *DescribeSessionMessagesResponseBodyMessages) SetArguments(v string) *DescribeSessionMessagesResponseBodyMessages {
	s.Arguments = &v
	return s
}

func (s *DescribeSessionMessagesResponseBodyMessages) SetContent(v string) *DescribeSessionMessagesResponseBodyMessages {
	s.Content = &v
	return s
}

func (s *DescribeSessionMessagesResponseBodyMessages) SetId(v string) *DescribeSessionMessagesResponseBodyMessages {
	s.Id = &v
	return s
}

func (s *DescribeSessionMessagesResponseBodyMessages) SetReasoningContent(v string) *DescribeSessionMessagesResponseBodyMessages {
	s.ReasoningContent = &v
	return s
}

func (s *DescribeSessionMessagesResponseBodyMessages) SetToolName(v string) *DescribeSessionMessagesResponseBodyMessages {
	s.ToolName = &v
	return s
}

func (s *DescribeSessionMessagesResponseBodyMessages) SetType(v string) *DescribeSessionMessagesResponseBodyMessages {
	s.Type = &v
	return s
}

func (s *DescribeSessionMessagesResponseBodyMessages) Validate() error {
	return dara.Validate(s)
}
