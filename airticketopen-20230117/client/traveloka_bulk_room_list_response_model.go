// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBulkRoomListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaBulkRoomListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaBulkRoomListResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaBulkRoomListResponseBody) *TravelokaBulkRoomListResponse
	GetBody() *TravelokaBulkRoomListResponseBody
}

type TravelokaBulkRoomListResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaBulkRoomListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaBulkRoomListResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBulkRoomListResponse) GoString() string {
	return s.String()
}

func (s *TravelokaBulkRoomListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaBulkRoomListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaBulkRoomListResponse) GetBody() *TravelokaBulkRoomListResponseBody {
	return s.Body
}

func (s *TravelokaBulkRoomListResponse) SetHeaders(v map[string]*string) *TravelokaBulkRoomListResponse {
	s.Headers = v
	return s
}

func (s *TravelokaBulkRoomListResponse) SetStatusCode(v int32) *TravelokaBulkRoomListResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaBulkRoomListResponse) SetBody(v *TravelokaBulkRoomListResponseBody) *TravelokaBulkRoomListResponse {
	s.Body = v
	return s
}

func (s *TravelokaBulkRoomListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
