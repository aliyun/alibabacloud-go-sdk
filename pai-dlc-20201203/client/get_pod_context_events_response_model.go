// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodContextEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPodContextEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPodContextEventsResponse
	GetStatusCode() *int32
	SetBody(v *GetPodContextEventsResponseBody) *GetPodContextEventsResponse
	GetBody() *GetPodContextEventsResponseBody
}

type GetPodContextEventsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPodContextEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPodContextEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPodContextEventsResponse) GoString() string {
	return s.String()
}

func (s *GetPodContextEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPodContextEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPodContextEventsResponse) GetBody() *GetPodContextEventsResponseBody {
	return s.Body
}

func (s *GetPodContextEventsResponse) SetHeaders(v map[string]*string) *GetPodContextEventsResponse {
	s.Headers = v
	return s
}

func (s *GetPodContextEventsResponse) SetStatusCode(v int32) *GetPodContextEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPodContextEventsResponse) SetBody(v *GetPodContextEventsResponseBody) *GetPodContextEventsResponse {
	s.Body = v
	return s
}

func (s *GetPodContextEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
