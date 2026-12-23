// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddNisTrafficAnalyzerDataMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddNisTrafficAnalyzerDataMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddNisTrafficAnalyzerDataMappingResponse
	GetStatusCode() *int32
	SetBody(v *AddNisTrafficAnalyzerDataMappingResponseBody) *AddNisTrafficAnalyzerDataMappingResponse
	GetBody() *AddNisTrafficAnalyzerDataMappingResponseBody
}

type AddNisTrafficAnalyzerDataMappingResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddNisTrafficAnalyzerDataMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddNisTrafficAnalyzerDataMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s AddNisTrafficAnalyzerDataMappingResponse) GoString() string {
	return s.String()
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) GetBody() *AddNisTrafficAnalyzerDataMappingResponseBody {
	return s.Body
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) SetHeaders(v map[string]*string) *AddNisTrafficAnalyzerDataMappingResponse {
	s.Headers = v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) SetStatusCode(v int32) *AddNisTrafficAnalyzerDataMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) SetBody(v *AddNisTrafficAnalyzerDataMappingResponseBody) *AddNisTrafficAnalyzerDataMappingResponse {
	s.Body = v
	return s
}

func (s *AddNisTrafficAnalyzerDataMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
