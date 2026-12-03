// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDataAnalysisGraphResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryDataAnalysisGraphResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryDataAnalysisGraphResponse
	GetStatusCode() *int32
	SetBody(v *QueryDataAnalysisGraphResponseBody) *QueryDataAnalysisGraphResponse
	GetBody() *QueryDataAnalysisGraphResponseBody
}

type QueryDataAnalysisGraphResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryDataAnalysisGraphResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryDataAnalysisGraphResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryDataAnalysisGraphResponse) GoString() string {
	return s.String()
}

func (s *QueryDataAnalysisGraphResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryDataAnalysisGraphResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryDataAnalysisGraphResponse) GetBody() *QueryDataAnalysisGraphResponseBody {
	return s.Body
}

func (s *QueryDataAnalysisGraphResponse) SetHeaders(v map[string]*string) *QueryDataAnalysisGraphResponse {
	s.Headers = v
	return s
}

func (s *QueryDataAnalysisGraphResponse) SetStatusCode(v int32) *QueryDataAnalysisGraphResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryDataAnalysisGraphResponse) SetBody(v *QueryDataAnalysisGraphResponseBody) *QueryDataAnalysisGraphResponse {
	s.Body = v
	return s
}

func (s *QueryDataAnalysisGraphResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
