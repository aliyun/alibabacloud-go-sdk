// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChatSseResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ChatSseResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ChatSseResponse
	GetStatusCode() *int32
	SetId(v string) *ChatSseResponse
	GetId() *string
	SetEvent(v string) *ChatSseResponse
	GetEvent() *string
	SetBody(v string) *ChatSseResponse
	GetBody() *string
}

type ChatSseResponse struct {
	Headers    map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Id         *string            `json:"id,omitempty" xml:"id,omitempty"`
	Event      *string            `json:"event,omitempty" xml:"event,omitempty"`
	Body       *string            `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ChatSseResponse) String() string {
	return dara.Prettify(s)
}

func (s ChatSseResponse) GoString() string {
	return s.String()
}

func (s *ChatSseResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ChatSseResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ChatSseResponse) GetId() *string {
	return s.Id
}

func (s *ChatSseResponse) GetEvent() *string {
	return s.Event
}

func (s *ChatSseResponse) GetBody() *string {
	return s.Body
}

func (s *ChatSseResponse) SetHeaders(v map[string]*string) *ChatSseResponse {
	s.Headers = v
	return s
}

func (s *ChatSseResponse) SetStatusCode(v int32) *ChatSseResponse {
	s.StatusCode = &v
	return s
}

func (s *ChatSseResponse) SetId(v string) *ChatSseResponse {
	s.Id = &v
	return s
}

func (s *ChatSseResponse) SetEvent(v string) *ChatSseResponse {
	s.Event = &v
	return s
}

func (s *ChatSseResponse) SetBody(v string) *ChatSseResponse {
	s.Body = &v
	return s
}

func (s *ChatSseResponse) Validate() error {
	return dara.Validate(s)
}
