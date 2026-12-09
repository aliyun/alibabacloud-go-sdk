// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobPagedEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobPagedEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobPagedEventsResponse
	GetStatusCode() *int32
	SetBody(v *GetJobPagedEventsResponseBody) *GetJobPagedEventsResponse
	GetBody() *GetJobPagedEventsResponseBody
}

type GetJobPagedEventsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobPagedEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobPagedEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobPagedEventsResponse) GoString() string {
	return s.String()
}

func (s *GetJobPagedEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobPagedEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobPagedEventsResponse) GetBody() *GetJobPagedEventsResponseBody {
	return s.Body
}

func (s *GetJobPagedEventsResponse) SetHeaders(v map[string]*string) *GetJobPagedEventsResponse {
	s.Headers = v
	return s
}

func (s *GetJobPagedEventsResponse) SetStatusCode(v int32) *GetJobPagedEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobPagedEventsResponse) SetBody(v *GetJobPagedEventsResponseBody) *GetJobPagedEventsResponse {
	s.Body = v
	return s
}

func (s *GetJobPagedEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
