// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDrSitePairResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDrSitePairResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDrSitePairResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDrSitePairResponseBody) *DeleteDrSitePairResponse
	GetBody() *DeleteDrSitePairResponseBody
}

type DeleteDrSitePairResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDrSitePairResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDrSitePairResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDrSitePairResponse) GoString() string {
	return s.String()
}

func (s *DeleteDrSitePairResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDrSitePairResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDrSitePairResponse) GetBody() *DeleteDrSitePairResponseBody {
	return s.Body
}

func (s *DeleteDrSitePairResponse) SetHeaders(v map[string]*string) *DeleteDrSitePairResponse {
	s.Headers = v
	return s
}

func (s *DeleteDrSitePairResponse) SetStatusCode(v int32) *DeleteDrSitePairResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDrSitePairResponse) SetBody(v *DeleteDrSitePairResponseBody) *DeleteDrSitePairResponse {
	s.Body = v
	return s
}

func (s *DeleteDrSitePairResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
