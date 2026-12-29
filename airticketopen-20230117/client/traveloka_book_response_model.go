// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaBookResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaBookResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaBookResponseBody) *TravelokaBookResponse
	GetBody() *TravelokaBookResponseBody
}

type TravelokaBookResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaBookResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaBookResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookResponse) GoString() string {
	return s.String()
}

func (s *TravelokaBookResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaBookResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaBookResponse) GetBody() *TravelokaBookResponseBody {
	return s.Body
}

func (s *TravelokaBookResponse) SetHeaders(v map[string]*string) *TravelokaBookResponse {
	s.Headers = v
	return s
}

func (s *TravelokaBookResponse) SetStatusCode(v int32) *TravelokaBookResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaBookResponse) SetBody(v *TravelokaBookResponseBody) *TravelokaBookResponse {
	s.Body = v
	return s
}

func (s *TravelokaBookResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
