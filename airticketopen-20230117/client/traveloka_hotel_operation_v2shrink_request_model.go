// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelOperationV2ShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCountryISOsShrink(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetCountryISOsShrink() *string
	SetFieldsShrink(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetFieldsShrink() *string
	SetFrom(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetFrom() *string
	SetLastUpdateTime(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetLastUpdateTime() *string
	SetLocale(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetLocale() *string
	SetProviderHotelIdsShrink(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetProviderHotelIdsShrink() *string
	SetTo(v string) *TravelokaHotelOperationV2ShrinkRequest
	GetTo() *string
}

type TravelokaHotelOperationV2ShrinkRequest struct {
	// example:
	//
	// ["ID","CN"]
	CountryISOsShrink *string `json:"countryISOs,omitempty" xml:"countryISOs,omitempty"`
	// example:
	//
	// ["property","rooms"]
	FieldsShrink *string `json:"fields,omitempty" xml:"fields,omitempty"`
	// example:
	//
	// 1
	From *string `json:"from,omitempty" xml:"from,omitempty"`
	// example:
	//
	// 2026-10-19T00:00:00.000Z
	LastUpdateTime *string `json:"lastUpdateTime,omitempty" xml:"lastUpdateTime,omitempty"`
	// example:
	//
	// en_US
	Locale *string `json:"locale,omitempty" xml:"locale,omitempty"`
	// example:
	//
	// ["H001","H002"]
	ProviderHotelIdsShrink *string `json:"providerHotelIds,omitempty" xml:"providerHotelIds,omitempty"`
	// example:
	//
	// 20
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s TravelokaHotelOperationV2ShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2ShrinkRequest) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetCountryISOsShrink() *string {
	return s.CountryISOsShrink
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetFieldsShrink() *string {
	return s.FieldsShrink
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetFrom() *string {
	return s.From
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetLastUpdateTime() *string {
	return s.LastUpdateTime
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetProviderHotelIdsShrink() *string {
	return s.ProviderHotelIdsShrink
}

func (s *TravelokaHotelOperationV2ShrinkRequest) GetTo() *string {
	return s.To
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetCountryISOsShrink(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.CountryISOsShrink = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetFieldsShrink(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.FieldsShrink = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetFrom(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.From = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetLastUpdateTime(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.LastUpdateTime = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetLocale(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.Locale = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetProviderHotelIdsShrink(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.ProviderHotelIdsShrink = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) SetTo(v string) *TravelokaHotelOperationV2ShrinkRequest {
	s.To = &v
	return s
}

func (s *TravelokaHotelOperationV2ShrinkRequest) Validate() error {
	return dara.Validate(s)
}
