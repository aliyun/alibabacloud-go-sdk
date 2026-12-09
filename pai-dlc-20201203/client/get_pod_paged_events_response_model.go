// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodPagedEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPodPagedEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPodPagedEventsResponse
	GetStatusCode() *int32
	SetBody(v *GetPodPagedEventsResponseBody) *GetPodPagedEventsResponse
	GetBody() *GetPodPagedEventsResponseBody
}

type GetPodPagedEventsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPodPagedEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPodPagedEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPodPagedEventsResponse) GoString() string {
	return s.String()
}

func (s *GetPodPagedEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPodPagedEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPodPagedEventsResponse) GetBody() *GetPodPagedEventsResponseBody {
	return s.Body
}

func (s *GetPodPagedEventsResponse) SetHeaders(v map[string]*string) *GetPodPagedEventsResponse {
	s.Headers = v
	return s
}

func (s *GetPodPagedEventsResponse) SetStatusCode(v int32) *GetPodPagedEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPodPagedEventsResponse) SetBody(v *GetPodPagedEventsResponseBody) *GetPodPagedEventsResponse {
	s.Body = v
	return s
}

func (s *GetPodPagedEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
