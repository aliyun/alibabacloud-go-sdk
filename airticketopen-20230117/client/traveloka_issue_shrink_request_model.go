// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHotelBookingShrink(v string) *TravelokaIssueShrinkRequest
	GetHotelBookingShrink() *string
}

type TravelokaIssueShrinkRequest struct {
	HotelBookingShrink *string `json:"hotelBooking,omitempty" xml:"hotelBooking,omitempty"`
}

func (s TravelokaIssueShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaIssueShrinkRequest) GetHotelBookingShrink() *string {
	return s.HotelBookingShrink
}

func (s *TravelokaIssueShrinkRequest) SetHotelBookingShrink(v string) *TravelokaIssueShrinkRequest {
	s.HotelBookingShrink = &v
	return s
}

func (s *TravelokaIssueShrinkRequest) Validate() error {
	return dara.Validate(s)
}
