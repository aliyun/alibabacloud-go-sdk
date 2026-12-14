// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTicketNotesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTicketId(v string) *ListTicketNotesRequest
	GetTicketId() *string
}

type ListTicketNotesRequest struct {
	// This parameter is required.
	TicketId *string `json:"TicketId,omitempty" xml:"TicketId,omitempty"`
}

func (s ListTicketNotesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTicketNotesRequest) GoString() string {
	return s.String()
}

func (s *ListTicketNotesRequest) GetTicketId() *string {
	return s.TicketId
}

func (s *ListTicketNotesRequest) SetTicketId(v string) *ListTicketNotesRequest {
	s.TicketId = &v
	return s
}

func (s *ListTicketNotesRequest) Validate() error {
	return dara.Validate(s)
}
