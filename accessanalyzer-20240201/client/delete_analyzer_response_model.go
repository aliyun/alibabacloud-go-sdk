// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAnalyzerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAnalyzerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAnalyzerResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAnalyzerResponseBody) *DeleteAnalyzerResponse
	GetBody() *DeleteAnalyzerResponseBody
}

type DeleteAnalyzerResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAnalyzerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAnalyzerResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAnalyzerResponse) GoString() string {
	return s.String()
}

func (s *DeleteAnalyzerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAnalyzerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAnalyzerResponse) GetBody() *DeleteAnalyzerResponseBody {
	return s.Body
}

func (s *DeleteAnalyzerResponse) SetHeaders(v map[string]*string) *DeleteAnalyzerResponse {
	s.Headers = v
	return s
}

func (s *DeleteAnalyzerResponse) SetStatusCode(v int32) *DeleteAnalyzerResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAnalyzerResponse) SetBody(v *DeleteAnalyzerResponseBody) *DeleteAnalyzerResponse {
	s.Body = v
	return s
}

func (s *DeleteAnalyzerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
