// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStreamAgentEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *StreamAgentEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *StreamAgentEventsResponse
	GetStatusCode() *int32
	SetId(v string) *StreamAgentEventsResponse
	GetId() *string
	SetEvent(v string) *StreamAgentEventsResponse
	GetEvent() *string
	SetBody(v *StreamAgentEventsResponseBody) *StreamAgentEventsResponse
	GetBody() *StreamAgentEventsResponseBody
}

type StreamAgentEventsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Id         *string                        `json:"id,omitempty" xml:"id,omitempty"`
	Event      *string                        `json:"event,omitempty" xml:"event,omitempty"`
	Body       *StreamAgentEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StreamAgentEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s StreamAgentEventsResponse) GoString() string {
	return s.String()
}

func (s *StreamAgentEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *StreamAgentEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *StreamAgentEventsResponse) GetId() *string {
	return s.Id
}

func (s *StreamAgentEventsResponse) GetEvent() *string {
	return s.Event
}

func (s *StreamAgentEventsResponse) GetBody() *StreamAgentEventsResponseBody {
	return s.Body
}

func (s *StreamAgentEventsResponse) SetHeaders(v map[string]*string) *StreamAgentEventsResponse {
	s.Headers = v
	return s
}

func (s *StreamAgentEventsResponse) SetStatusCode(v int32) *StreamAgentEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *StreamAgentEventsResponse) SetId(v string) *StreamAgentEventsResponse {
	s.Id = &v
	return s
}

func (s *StreamAgentEventsResponse) SetEvent(v string) *StreamAgentEventsResponse {
	s.Event = &v
	return s
}

func (s *StreamAgentEventsResponse) SetBody(v *StreamAgentEventsResponseBody) *StreamAgentEventsResponse {
	s.Body = v
	return s
}

func (s *StreamAgentEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
