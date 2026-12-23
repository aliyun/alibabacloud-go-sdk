// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNisTrafficAnalyzerDataMappingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyNisTrafficAnalyzerDataMappingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyNisTrafficAnalyzerDataMappingResponse
	GetStatusCode() *int32
	SetBody(v *ModifyNisTrafficAnalyzerDataMappingResponseBody) *ModifyNisTrafficAnalyzerDataMappingResponse
	GetBody() *ModifyNisTrafficAnalyzerDataMappingResponseBody
}

type ModifyNisTrafficAnalyzerDataMappingResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyNisTrafficAnalyzerDataMappingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyNisTrafficAnalyzerDataMappingResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyNisTrafficAnalyzerDataMappingResponse) GoString() string {
	return s.String()
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) GetBody() *ModifyNisTrafficAnalyzerDataMappingResponseBody {
	return s.Body
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) SetHeaders(v map[string]*string) *ModifyNisTrafficAnalyzerDataMappingResponse {
	s.Headers = v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) SetStatusCode(v int32) *ModifyNisTrafficAnalyzerDataMappingResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) SetBody(v *ModifyNisTrafficAnalyzerDataMappingResponseBody) *ModifyNisTrafficAnalyzerDataMappingResponse {
	s.Body = v
	return s
}

func (s *ModifyNisTrafficAnalyzerDataMappingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
