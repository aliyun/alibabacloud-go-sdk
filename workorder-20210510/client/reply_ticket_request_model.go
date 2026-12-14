// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReplyTicketRequest interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *ReplyTicketRequest
	GetContent() *string
	SetSecContent(v string) *ReplyTicketRequest
	GetSecContent() *string
	SetTicketId(v string) *ReplyTicketRequest
	GetTicketId() *string
}

type ReplyTicketRequest struct {
	// This parameter is required.
	Content    *string `json:"Content,omitempty" xml:"Content,omitempty"`
	SecContent *string `json:"SecContent,omitempty" xml:"SecContent,omitempty"`
	// This parameter is required.
	TicketId *string `json:"TicketId,omitempty" xml:"TicketId,omitempty"`
}

func (s ReplyTicketRequest) String() string {
	return dara.Prettify(s)
}

func (s ReplyTicketRequest) GoString() string {
	return s.String()
}

func (s *ReplyTicketRequest) GetContent() *string {
	return s.Content
}

func (s *ReplyTicketRequest) GetSecContent() *string {
	return s.SecContent
}

func (s *ReplyTicketRequest) GetTicketId() *string {
	return s.TicketId
}

func (s *ReplyTicketRequest) SetContent(v string) *ReplyTicketRequest {
	s.Content = &v
	return s
}

func (s *ReplyTicketRequest) SetSecContent(v string) *ReplyTicketRequest {
	s.SecContent = &v
	return s
}

func (s *ReplyTicketRequest) SetTicketId(v string) *ReplyTicketRequest {
	s.TicketId = &v
	return s
}

func (s *ReplyTicketRequest) Validate() error {
	return dara.Validate(s)
}
