// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaBookingSummaryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAvailabilityToken(v string) *TravelokaBookingSummaryRequest
	GetAvailabilityToken() *string
	SetBookingToken(v string) *TravelokaBookingSummaryRequest
	GetBookingToken() *string
	SetIssuanceId(v string) *TravelokaBookingSummaryRequest
	GetIssuanceId() *string
	SetUniqueId(v string) *TravelokaBookingSummaryRequest
	GetUniqueId() *string
}

type TravelokaBookingSummaryRequest struct {
	// example:
	//
	// T1
	AvailabilityToken *string `json:"availabilityToken,omitempty" xml:"availabilityToken,omitempty"`
	// example:
	//
	// BT1
	BookingToken *string `json:"bookingToken,omitempty" xml:"bookingToken,omitempty"`
	// example:
	//
	// ON123456
	IssuanceId *string `json:"issuanceId,omitempty" xml:"issuanceId,omitempty"`
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaBookingSummaryRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaBookingSummaryRequest) GoString() string {
	return s.String()
}

func (s *TravelokaBookingSummaryRequest) GetAvailabilityToken() *string {
	return s.AvailabilityToken
}

func (s *TravelokaBookingSummaryRequest) GetBookingToken() *string {
	return s.BookingToken
}

func (s *TravelokaBookingSummaryRequest) GetIssuanceId() *string {
	return s.IssuanceId
}

func (s *TravelokaBookingSummaryRequest) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaBookingSummaryRequest) SetAvailabilityToken(v string) *TravelokaBookingSummaryRequest {
	s.AvailabilityToken = &v
	return s
}

func (s *TravelokaBookingSummaryRequest) SetBookingToken(v string) *TravelokaBookingSummaryRequest {
	s.BookingToken = &v
	return s
}

func (s *TravelokaBookingSummaryRequest) SetIssuanceId(v string) *TravelokaBookingSummaryRequest {
	s.IssuanceId = &v
	return s
}

func (s *TravelokaBookingSummaryRequest) SetUniqueId(v string) *TravelokaBookingSummaryRequest {
	s.UniqueId = &v
	return s
}

func (s *TravelokaBookingSummaryRequest) Validate() error {
	return dara.Validate(s)
}
