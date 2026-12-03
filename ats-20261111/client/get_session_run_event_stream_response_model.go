// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSessionRunEventStreamResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSessionRunEventStreamResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSessionRunEventStreamResponse
	GetStatusCode() *int32
	SetId(v string) *GetSessionRunEventStreamResponse
	GetId() *string
	SetEvent(v string) *GetSessionRunEventStreamResponse
	GetEvent() *string
	SetBody(v *GetSessionRunEventStreamResponseBody) *GetSessionRunEventStreamResponse
	GetBody() *GetSessionRunEventStreamResponseBody
}

type GetSessionRunEventStreamResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Id         *string                               `json:"id,omitempty" xml:"id,omitempty"`
	Event      *string                               `json:"event,omitempty" xml:"event,omitempty"`
	Body       *GetSessionRunEventStreamResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSessionRunEventStreamResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSessionRunEventStreamResponse) GoString() string {
	return s.String()
}

func (s *GetSessionRunEventStreamResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSessionRunEventStreamResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSessionRunEventStreamResponse) GetId() *string {
	return s.Id
}

func (s *GetSessionRunEventStreamResponse) GetEvent() *string {
	return s.Event
}

func (s *GetSessionRunEventStreamResponse) GetBody() *GetSessionRunEventStreamResponseBody {
	return s.Body
}

func (s *GetSessionRunEventStreamResponse) SetHeaders(v map[string]*string) *GetSessionRunEventStreamResponse {
	s.Headers = v
	return s
}

func (s *GetSessionRunEventStreamResponse) SetStatusCode(v int32) *GetSessionRunEventStreamResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSessionRunEventStreamResponse) SetId(v string) *GetSessionRunEventStreamResponse {
	s.Id = &v
	return s
}

func (s *GetSessionRunEventStreamResponse) SetEvent(v string) *GetSessionRunEventStreamResponse {
	s.Event = &v
	return s
}

func (s *GetSessionRunEventStreamResponse) SetBody(v *GetSessionRunEventStreamResponseBody) *GetSessionRunEventStreamResponse {
	s.Body = v
	return s
}

func (s *GetSessionRunEventStreamResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
