// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobLogViewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobLogViewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobLogViewResponse
	GetStatusCode() *int32
	SetBody(v *GetJobLogViewResponseBody) *GetJobLogViewResponse
	GetBody() *GetJobLogViewResponseBody
}

type GetJobLogViewResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobLogViewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobLogViewResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobLogViewResponse) GoString() string {
	return s.String()
}

func (s *GetJobLogViewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobLogViewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobLogViewResponse) GetBody() *GetJobLogViewResponseBody {
	return s.Body
}

func (s *GetJobLogViewResponse) SetHeaders(v map[string]*string) *GetJobLogViewResponse {
	s.Headers = v
	return s
}

func (s *GetJobLogViewResponse) SetStatusCode(v int32) *GetJobLogViewResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobLogViewResponse) SetBody(v *GetJobLogViewResponseBody) *GetJobLogViewResponse {
	s.Body = v
	return s
}

func (s *GetJobLogViewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
