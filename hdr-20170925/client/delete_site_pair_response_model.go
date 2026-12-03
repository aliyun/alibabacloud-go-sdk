// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSitePairResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSitePairResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSitePairResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSitePairResponseBody) *DeleteSitePairResponse
	GetBody() *DeleteSitePairResponseBody
}

type DeleteSitePairResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSitePairResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSitePairResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSitePairResponse) GoString() string {
	return s.String()
}

func (s *DeleteSitePairResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSitePairResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSitePairResponse) GetBody() *DeleteSitePairResponseBody {
	return s.Body
}

func (s *DeleteSitePairResponse) SetHeaders(v map[string]*string) *DeleteSitePairResponse {
	s.Headers = v
	return s
}

func (s *DeleteSitePairResponse) SetStatusCode(v int32) *DeleteSitePairResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSitePairResponse) SetBody(v *DeleteSitePairResponseBody) *DeleteSitePairResponse {
	s.Body = v
	return s
}

func (s *DeleteSitePairResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
