// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaCancelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaCancelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaCancelResponse
	GetStatusCode() *int32
	SetBody(v *TravelokaCancelResponseBody) *TravelokaCancelResponse
	GetBody() *TravelokaCancelResponseBody
}

type TravelokaCancelResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaCancelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaCancelResponse) String() string {
	return dara.Prettify(s)
}

func (s TravelokaCancelResponse) GoString() string {
	return s.String()
}

func (s *TravelokaCancelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaCancelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaCancelResponse) GetBody() *TravelokaCancelResponseBody {
	return s.Body
}

func (s *TravelokaCancelResponse) SetHeaders(v map[string]*string) *TravelokaCancelResponse {
	s.Headers = v
	return s
}

func (s *TravelokaCancelResponse) SetStatusCode(v int32) *TravelokaCancelResponse {
	s.StatusCode = &v
	return s
}

func (s *TravelokaCancelResponse) SetBody(v *TravelokaCancelResponseBody) *TravelokaCancelResponse {
	s.Body = v
	return s
}

func (s *TravelokaCancelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
