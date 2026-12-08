// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAgentEventContent interface {
	dara.Model
	String() string
	GoString() string
	SetText(v string) *AgentEventContent
	GetText() *string
	SetType(v string) *AgentEventContent
	GetType() *string
}

type AgentEventContent struct {
	// The content text.
	//
	// example:
	//
	// Hello!
	Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
	// The content type.
	//
	// example:
	//
	// text
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s AgentEventContent) String() string {
	return dara.Prettify(s)
}

func (s AgentEventContent) GoString() string {
	return s.String()
}

func (s *AgentEventContent) GetText() *string {
	return s.Text
}

func (s *AgentEventContent) GetType() *string {
	return s.Type
}

func (s *AgentEventContent) SetText(v string) *AgentEventContent {
	s.Text = &v
	return s
}

func (s *AgentEventContent) SetType(v string) *AgentEventContent {
	s.Type = &v
	return s
}

func (s *AgentEventContent) Validate() error {
	return dara.Validate(s)
}
