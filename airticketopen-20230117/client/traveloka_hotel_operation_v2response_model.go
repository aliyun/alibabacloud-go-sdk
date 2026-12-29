// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelOperationV2Response interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TravelokaHotelOperationV2Response
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TravelokaHotelOperationV2Response
	GetStatusCode() *int32
	SetBody(v *TravelokaHotelOperationV2ResponseBody) *TravelokaHotelOperationV2Response
	GetBody() *TravelokaHotelOperationV2ResponseBody
}

type TravelokaHotelOperationV2Response struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TravelokaHotelOperationV2ResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TravelokaHotelOperationV2Response) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2Response) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2Response) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TravelokaHotelOperationV2Response) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TravelokaHotelOperationV2Response) GetBody() *TravelokaHotelOperationV2ResponseBody {
	return s.Body
}

func (s *TravelokaHotelOperationV2Response) SetHeaders(v map[string]*string) *TravelokaHotelOperationV2Response {
	s.Headers = v
	return s
}

func (s *TravelokaHotelOperationV2Response) SetStatusCode(v int32) *TravelokaHotelOperationV2Response {
	s.StatusCode = &v
	return s
}

func (s *TravelokaHotelOperationV2Response) SetBody(v *TravelokaHotelOperationV2ResponseBody) *TravelokaHotelOperationV2Response {
	s.Body = v
	return s
}

func (s *TravelokaHotelOperationV2Response) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
