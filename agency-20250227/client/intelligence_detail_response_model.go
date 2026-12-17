// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *IntelligenceDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *IntelligenceDetailResponse
	GetStatusCode() *int32
	SetBody(v *IntelligenceDetailResponseBody) *IntelligenceDetailResponse
	GetBody() *IntelligenceDetailResponseBody
}

type IntelligenceDetailResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *IntelligenceDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s IntelligenceDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceDetailResponse) GoString() string {
	return s.String()
}

func (s *IntelligenceDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *IntelligenceDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *IntelligenceDetailResponse) GetBody() *IntelligenceDetailResponseBody {
	return s.Body
}

func (s *IntelligenceDetailResponse) SetHeaders(v map[string]*string) *IntelligenceDetailResponse {
	s.Headers = v
	return s
}

func (s *IntelligenceDetailResponse) SetStatusCode(v int32) *IntelligenceDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *IntelligenceDetailResponse) SetBody(v *IntelligenceDetailResponseBody) *IntelligenceDetailResponse {
	s.Body = v
	return s
}

func (s *IntelligenceDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
