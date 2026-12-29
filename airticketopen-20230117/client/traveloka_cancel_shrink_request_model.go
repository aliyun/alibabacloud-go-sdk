// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaCancelShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHotelBookingShrink(v string) *TravelokaCancelShrinkRequest
	GetHotelBookingShrink() *string
}

type TravelokaCancelShrinkRequest struct {
	HotelBookingShrink *string `json:"hotelBooking,omitempty" xml:"hotelBooking,omitempty"`
}

func (s TravelokaCancelShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaCancelShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaCancelShrinkRequest) GetHotelBookingShrink() *string {
	return s.HotelBookingShrink
}

func (s *TravelokaCancelShrinkRequest) SetHotelBookingShrink(v string) *TravelokaCancelShrinkRequest {
	s.HotelBookingShrink = &v
	return s
}

func (s *TravelokaCancelShrinkRequest) Validate() error {
	return dara.Validate(s)
}
