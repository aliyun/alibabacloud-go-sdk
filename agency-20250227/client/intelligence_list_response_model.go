// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *IntelligenceListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *IntelligenceListResponse
	GetStatusCode() *int32
	SetBody(v *IntelligenceListResponseBody) *IntelligenceListResponse
	GetBody() *IntelligenceListResponseBody
}

type IntelligenceListResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *IntelligenceListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s IntelligenceListResponse) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceListResponse) GoString() string {
	return s.String()
}

func (s *IntelligenceListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *IntelligenceListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *IntelligenceListResponse) GetBody() *IntelligenceListResponseBody {
	return s.Body
}

func (s *IntelligenceListResponse) SetHeaders(v map[string]*string) *IntelligenceListResponse {
	s.Headers = v
	return s
}

func (s *IntelligenceListResponse) SetStatusCode(v int32) *IntelligenceListResponse {
	s.StatusCode = &v
	return s
}

func (s *IntelligenceListResponse) SetBody(v *IntelligenceListResponseBody) *IntelligenceListResponse {
	s.Body = v
	return s
}

func (s *IntelligenceListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
