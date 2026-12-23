// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveNisTrafficAnalyzerDataMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveNisTrafficAnalyzerDataMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveNisTrafficAnalyzerDataMappingResponse
	GetStatusCode() *int32
	SetBody(v *RemoveNisTrafficAnalyzerDataMappingResponseBody) *RemoveNisTrafficAnalyzerDataMappingResponse
	GetBody() *RemoveNisTrafficAnalyzerDataMappingResponseBody
}

type RemoveNisTrafficAnalyzerDataMappingResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveNisTrafficAnalyzerDataMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveNisTrafficAnalyzerDataMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveNisTrafficAnalyzerDataMappingResponse) GoString() string {
	return s.String()
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) GetBody() *RemoveNisTrafficAnalyzerDataMappingResponseBody {
	return s.Body
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) SetHeaders(v map[string]*string) *RemoveNisTrafficAnalyzerDataMappingResponse {
	s.Headers = v
	return s
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) SetStatusCode(v int32) *RemoveNisTrafficAnalyzerDataMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) SetBody(v *RemoveNisTrafficAnalyzerDataMappingResponseBody) *RemoveNisTrafficAnalyzerDataMappingResponse {
	s.Body = v
	return s
}

func (s *RemoveNisTrafficAnalyzerDataMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
