// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMatchImageCacheResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *MatchImageCacheResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *MatchImageCacheResponse
	GetStatusCode() *int32
	SetBody(v *MatchImageCacheResponseBody) *MatchImageCacheResponse
	GetBody() *MatchImageCacheResponseBody
}

type MatchImageCacheResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *MatchImageCacheResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MatchImageCacheResponse) String() string {
	return dara.Prettify(s)
}

func (s MatchImageCacheResponse) GoString() string {
	return s.String()
}

func (s *MatchImageCacheResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *MatchImageCacheResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *MatchImageCacheResponse) GetBody() *MatchImageCacheResponseBody {
	return s.Body
}

func (s *MatchImageCacheResponse) SetHeaders(v map[string]*string) *MatchImageCacheResponse {
	s.Headers = v
	return s
}

func (s *MatchImageCacheResponse) SetStatusCode(v int32) *MatchImageCacheResponse {
	s.StatusCode = &v
	return s
}

func (s *MatchImageCacheResponse) SetBody(v *MatchImageCacheResponseBody) *MatchImageCacheResponse {
	s.Body = v
	return s
}

func (s *MatchImageCacheResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
