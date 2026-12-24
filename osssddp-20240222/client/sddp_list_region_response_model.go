// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListRegionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpListRegionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpListRegionResponse
	GetStatusCode() *int32
	SetBody(v *SddpListRegionResponseBody) *SddpListRegionResponse
	GetBody() *SddpListRegionResponseBody
}

type SddpListRegionResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpListRegionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpListRegionResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpListRegionResponse) GoString() string {
	return s.String()
}

func (s *SddpListRegionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpListRegionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpListRegionResponse) GetBody() *SddpListRegionResponseBody {
	return s.Body
}

func (s *SddpListRegionResponse) SetHeaders(v map[string]*string) *SddpListRegionResponse {
	s.Headers = v
	return s
}

func (s *SddpListRegionResponse) SetStatusCode(v int32) *SddpListRegionResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpListRegionResponse) SetBody(v *SddpListRegionResponseBody) *SddpListRegionResponse {
	s.Body = v
	return s
}

func (s *SddpListRegionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
