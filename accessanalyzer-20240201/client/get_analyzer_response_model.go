// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAnalyzerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAnalyzerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAnalyzerResponse
	GetStatusCode() *int32
	SetBody(v *GetAnalyzerResponseBody) *GetAnalyzerResponse
	GetBody() *GetAnalyzerResponseBody
}

type GetAnalyzerResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAnalyzerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAnalyzerResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAnalyzerResponse) GoString() string {
	return s.String()
}

func (s *GetAnalyzerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAnalyzerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAnalyzerResponse) GetBody() *GetAnalyzerResponseBody {
	return s.Body
}

func (s *GetAnalyzerResponse) SetHeaders(v map[string]*string) *GetAnalyzerResponse {
	s.Headers = v
	return s
}

func (s *GetAnalyzerResponse) SetStatusCode(v int32) *GetAnalyzerResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAnalyzerResponse) SetBody(v *GetAnalyzerResponseBody) *GetAnalyzerResponse {
	s.Body = v
	return s
}

func (s *GetAnalyzerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
