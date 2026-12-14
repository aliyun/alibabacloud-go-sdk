// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCloseTicketRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTicketId(v string) *CloseTicketRequest
	GetTicketId() *string
}

type CloseTicketRequest struct {
	// This parameter is required.
	TicketId *string `json:"TicketId,omitempty" xml:"TicketId,omitempty"`
}

func (s CloseTicketRequest) String() string {
	return dara.Prettify(s)
}

func (s CloseTicketRequest) GoString() string {
	return s.String()
}

func (s *CloseTicketRequest) GetTicketId() *string {
	return s.TicketId
}

func (s *CloseTicketRequest) SetTicketId(v string) *CloseTicketRequest {
	s.TicketId = &v
	return s
}

func (s *CloseTicketRequest) Validate() error {
	return dara.Validate(s)
}
