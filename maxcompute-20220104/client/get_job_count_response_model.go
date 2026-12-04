// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobCountResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetJobCountResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetJobCountResponse
	GetStatusCode() *int32
	SetBody(v *GetJobCountResponseBody) *GetJobCountResponse
	GetBody() *GetJobCountResponseBody
}

type GetJobCountResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetJobCountResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetJobCountResponse) String() string {
	return dara.Prettify(s)
}

func (s GetJobCountResponse) GoString() string {
	return s.String()
}

func (s *GetJobCountResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetJobCountResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetJobCountResponse) GetBody() *GetJobCountResponseBody {
	return s.Body
}

func (s *GetJobCountResponse) SetHeaders(v map[string]*string) *GetJobCountResponse {
	s.Headers = v
	return s
}

func (s *GetJobCountResponse) SetStatusCode(v int32) *GetJobCountResponse {
	s.StatusCode = &v
	return s
}

func (s *GetJobCountResponse) SetBody(v *GetJobCountResponseBody) *GetJobCountResponse {
	s.Body = v
	return s
}

func (s *GetJobCountResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
