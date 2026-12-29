// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaRoomListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaRoomListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaRoomListResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaRoomListResponseBody) *TravelokaRoomListResponse
	GetBody() *TravelokaRoomListResponseBody
}

type TravelokaRoomListResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaRoomListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaRoomListResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaRoomListResponse) GoString() string {
	return s.String()
}

func (s *TravelokaRoomListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaRoomListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaRoomListResponse) GetBody() *TravelokaRoomListResponseBody {
	return s.Body
}

func (s *TravelokaRoomListResponse) SetHeaders(v map[string]*string) *TravelokaRoomListResponse {
	s.Headers = v
	return s
}

func (s *TravelokaRoomListResponse) SetStatusCode(v int32) *TravelokaRoomListResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaRoomListResponse) SetBody(v *TravelokaRoomListResponseBody) *TravelokaRoomListResponse {
	s.Body = v
	return s
}

func (s *TravelokaRoomListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
