// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAnalyzerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAnalyzerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAnalyzerResponse
	GetStatusCode() *int32
	SetBody(v *CreateAnalyzerResponseBody) *CreateAnalyzerResponse
	GetBody() *CreateAnalyzerResponseBody
}

type CreateAnalyzerResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAnalyzerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAnalyzerResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAnalyzerResponse) GoString() string {
	return s.String()
}

func (s *CreateAnalyzerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAnalyzerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAnalyzerResponse) GetBody() *CreateAnalyzerResponseBody {
	return s.Body
}

func (s *CreateAnalyzerResponse) SetHeaders(v map[string]*string) *CreateAnalyzerResponse {
	s.Headers = v
	return s
}

func (s *CreateAnalyzerResponse) SetStatusCode(v int32) *CreateAnalyzerResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAnalyzerResponse) SetBody(v *CreateAnalyzerResponseBody) *CreateAnalyzerResponse {
	s.Body = v
	return s
}

func (s *CreateAnalyzerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
