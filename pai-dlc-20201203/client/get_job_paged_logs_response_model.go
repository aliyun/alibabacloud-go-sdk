// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobPagedLogsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobPagedLogsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobPagedLogsResponse
	GetStatusCode() *int32
	SetBody(v *GetJobPagedLogsResponseBody) *GetJobPagedLogsResponse
	GetBody() *GetJobPagedLogsResponseBody
}

type GetJobPagedLogsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobPagedLogsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobPagedLogsResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobPagedLogsResponse) GoString() string {
	return s.String()
}

func (s *GetJobPagedLogsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobPagedLogsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobPagedLogsResponse) GetBody() *GetJobPagedLogsResponseBody {
	return s.Body
}

func (s *GetJobPagedLogsResponse) SetHeaders(v map[string]*string) *GetJobPagedLogsResponse {
	s.Headers = v
	return s
}

func (s *GetJobPagedLogsResponse) SetStatusCode(v int32) *GetJobPagedLogsResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobPagedLogsResponse) SetBody(v *GetJobPagedLogsResponseBody) *GetJobPagedLogsResponse {
	s.Body = v
	return s
}

func (s *GetJobPagedLogsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
