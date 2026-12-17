// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRcsMessageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAgentId(v string) *SendRcsMessageShrinkRequest
	GetAgentId() *string
	SetContentShrink(v string) *SendRcsMessageShrinkRequest
	GetContentShrink() *string
	SetExtra(v string) *SendRcsMessageShrinkRequest
	GetExtra() *string
	SetRecipient(v string) *SendRcsMessageShrinkRequest
	GetRecipient() *string
}

type SendRcsMessageShrinkRequest struct {
	// example:
	//
	// demo-agent
	AgentId       *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	ContentShrink *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// example:
	//
	// APPT-001
	Extra *string `json:"Extra,omitempty" xml:"Extra,omitempty"`
	// example:
	//
	// +12025550123
	Recipient *string `json:"Recipient,omitempty" xml:"Recipient,omitempty"`
}

func (s SendRcsMessageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageShrinkRequest) GoString() string {
	return s.String()
}

func (s *SendRcsMessageShrinkRequest) GetAgentId() *string {
	return s.AgentId
}

func (s *SendRcsMessageShrinkRequest) GetContentShrink() *string {
	return s.ContentShrink
}

func (s *SendRcsMessageShrinkRequest) GetExtra() *string {
	return s.Extra
}

func (s *SendRcsMessageShrinkRequest) GetRecipient() *string {
	return s.Recipient
}

func (s *SendRcsMessageShrinkRequest) SetAgentId(v string) *SendRcsMessageShrinkRequest {
	s.AgentId = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) SetContentShrink(v string) *SendRcsMessageShrinkRequest {
	s.ContentShrink = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) SetExtra(v string) *SendRcsMessageShrinkRequest {
	s.Extra = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) SetRecipient(v string) *SendRcsMessageShrinkRequest {
	s.Recipient = &v
	return s
}

func (s *SendRcsMessageShrinkRequest) Validate() error {
	return dara.Validate(s)
}
