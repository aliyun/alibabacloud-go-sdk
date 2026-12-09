// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLSampleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetRLSampleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetRLSampleResponse
	GetStatusCode() *int32
	SetBody(v *GetRLSampleResponseBody) *GetRLSampleResponse
	GetBody() *GetRLSampleResponseBody
}

type GetRLSampleResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetRLSampleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetRLSampleResponse) String() string {
	return dara.Prettify(s)
}

func (s GetRLSampleResponse) GoString() string {
	return s.String()
}

func (s *GetRLSampleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetRLSampleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetRLSampleResponse) GetBody() *GetRLSampleResponseBody {
	return s.Body
}

func (s *GetRLSampleResponse) SetHeaders(v map[string]*string) *GetRLSampleResponse {
	s.Headers = v
	return s
}

func (s *GetRLSampleResponse) SetStatusCode(v int32) *GetRLSampleResponse {
	s.StatusCode = &v
	return s
}

func (s *GetRLSampleResponse) SetBody(v *GetRLSampleResponseBody) *GetRLSampleResponse {
	s.Body = v
	return s
}

func (s *GetRLSampleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
