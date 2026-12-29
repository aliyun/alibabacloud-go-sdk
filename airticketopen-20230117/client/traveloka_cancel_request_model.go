// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaCancelRequest interface {
	dara.Model
	String() string
	GoString() string
	SetHotelBooking(v *TravelokaCancelRequestHotelBooking) *TravelokaCancelRequest
	GetHotelBooking() *TravelokaCancelRequestHotelBooking
}

type TravelokaCancelRequest struct {
	HotelBooking *TravelokaCancelRequestHotelBooking `json:"hotelBooking,omitempty" xml:"hotelBooking,omitempty" type:"Struct"`
}

func (s TravelokaCancelRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaCancelRequest) GoString() string {
	return s.String()
}

func (s *TravelokaCancelRequest) GetHotelBooking() *TravelokaCancelRequestHotelBooking {
	return s.HotelBooking
}

func (s *TravelokaCancelRequest) SetHotelBooking(v *TravelokaCancelRequestHotelBooking) *TravelokaCancelRequest {
	s.HotelBooking = v
	return s
}

func (s *TravelokaCancelRequest) Validate() error {
	if s.HotelBooking != nil {
		if err := s.HotelBooking.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TravelokaCancelRequestHotelBooking struct {
	HotelRoomBookingIds []*string `json:"hotelRoomBookingIds,omitempty" xml:"hotelRoomBookingIds,omitempty" type:"Repeated"`
	// example:
	//
	// ON123456
	IssuanceId *string `json:"issuanceId,omitempty" xml:"issuanceId,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaCancelRequestHotelBooking) String() string {
	return dara.Prettify(s)
}

func (s TravelokaCancelRequestHotelBooking) GoString() string {
	return s.String()
}

func (s *TravelokaCancelRequestHotelBooking) GetHotelRoomBookingIds() []*string {
	return s.HotelRoomBookingIds
}

func (s *TravelokaCancelRequestHotelBooking) GetIssuanceId() *string {
	return s.IssuanceId
}

func (s *TravelokaCancelRequestHotelBooking) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaCancelRequestHotelBooking) SetHotelRoomBookingIds(v []*string) *TravelokaCancelRequestHotelBooking {
	s.HotelRoomBookingIds = v
	return s
}

func (s *TravelokaCancelRequestHotelBooking) SetIssuanceId(v string) *TravelokaCancelRequestHotelBooking {
	s.IssuanceId = &v
	return s
}

func (s *TravelokaCancelRequestHotelBooking) SetUniqueId(v string) *TravelokaCancelRequestHotelBooking {
	s.UniqueId = &v
	return s
}

func (s *TravelokaCancelRequestHotelBooking) Validate() error {
	return dara.Validate(s)
}
