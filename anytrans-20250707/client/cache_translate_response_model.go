// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCacheTranslateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CacheTranslateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CacheTranslateResponse
	GetStatusCode() *int32
	SetBody(v *CacheTranslateResponseBody) *CacheTranslateResponse
	GetBody() *CacheTranslateResponseBody
}

type CacheTranslateResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CacheTranslateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CacheTranslateResponse) String() string {
	return dara.Prettify(s)
}

func (s CacheTranslateResponse) GoString() string {
	return s.String()
}

func (s *CacheTranslateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CacheTranslateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CacheTranslateResponse) GetBody() *CacheTranslateResponseBody {
	return s.Body
}

func (s *CacheTranslateResponse) SetHeaders(v map[string]*string) *CacheTranslateResponse {
	s.Headers = v
	return s
}

func (s *CacheTranslateResponse) SetStatusCode(v int32) *CacheTranslateResponse {
	s.StatusCode = &v
	return s
}

func (s *CacheTranslateResponse) SetBody(v *CacheTranslateResponseBody) *CacheTranslateResponse {
	s.Body = v
	return s
}

func (s *CacheTranslateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
