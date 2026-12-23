// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNisTrafficAnalyzerDataMappingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListNisTrafficAnalyzerDataMappingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListNisTrafficAnalyzerDataMappingsResponse
	GetStatusCode() *int32
	SetBody(v *ListNisTrafficAnalyzerDataMappingsResponseBody) *ListNisTrafficAnalyzerDataMappingsResponse
	GetBody() *ListNisTrafficAnalyzerDataMappingsResponseBody
}

type ListNisTrafficAnalyzerDataMappingsResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListNisTrafficAnalyzerDataMappingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListNisTrafficAnalyzerDataMappingsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListNisTrafficAnalyzerDataMappingsResponse) GoString() string {
	return s.String()
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) GetBody() *ListNisTrafficAnalyzerDataMappingsResponseBody {
	return s.Body
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) SetHeaders(v map[string]*string) *ListNisTrafficAnalyzerDataMappingsResponse {
	s.Headers = v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) SetStatusCode(v int32) *ListNisTrafficAnalyzerDataMappingsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) SetBody(v *ListNisTrafficAnalyzerDataMappingsResponseBody) *ListNisTrafficAnalyzerDataMappingsResponse {
	s.Body = v
	return s
}

func (s *ListNisTrafficAnalyzerDataMappingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
