// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceProcessRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *IntelligenceProcessRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *IntelligenceProcessRecordsResponse
	GetStatusCode() *int32
	SetBody(v *IntelligenceProcessRecordsResponseBody) *IntelligenceProcessRecordsResponse
	GetBody() *IntelligenceProcessRecordsResponseBody
}

type IntelligenceProcessRecordsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *IntelligenceProcessRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s IntelligenceProcessRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceProcessRecordsResponse) GoString() string {
	return s.String()
}

func (s *IntelligenceProcessRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *IntelligenceProcessRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *IntelligenceProcessRecordsResponse) GetBody() *IntelligenceProcessRecordsResponseBody {
	return s.Body
}

func (s *IntelligenceProcessRecordsResponse) SetHeaders(v map[string]*string) *IntelligenceProcessRecordsResponse {
	s.Headers = v
	return s
}

func (s *IntelligenceProcessRecordsResponse) SetStatusCode(v int32) *IntelligenceProcessRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *IntelligenceProcessRecordsResponse) SetBody(v *IntelligenceProcessRecordsResponseBody) *IntelligenceProcessRecordsResponse {
	s.Body = v
	return s
}

func (s *IntelligenceProcessRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
