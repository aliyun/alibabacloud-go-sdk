// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaHotelListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaHotelListResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaHotelListResponseBody) *TravelokaHotelListResponse
	GetBody() *TravelokaHotelListResponseBody
}

type TravelokaHotelListResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaHotelListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaHotelListResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelListResponse) GoString() string {
	return s.String()
}

func (s *TravelokaHotelListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaHotelListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaHotelListResponse) GetBody() *TravelokaHotelListResponseBody {
	return s.Body
}

func (s *TravelokaHotelListResponse) SetHeaders(v map[string]*string) *TravelokaHotelListResponse {
	s.Headers = v
	return s
}

func (s *TravelokaHotelListResponse) SetStatusCode(v int32) *TravelokaHotelListResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaHotelListResponse) SetBody(v *TravelokaHotelListResponseBody) *TravelokaHotelListResponse {
	s.Body = v
	return s
}

func (s *TravelokaHotelListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
