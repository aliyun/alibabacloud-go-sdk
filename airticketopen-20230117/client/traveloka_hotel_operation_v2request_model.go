// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaHotelOperationV2Request interface {
	dara.Model
	String() string
	GoString() string
	SetCountryISOs(v []*string) *TravelokaHotelOperationV2Request
	GetCountryISOs() []*string
	SetFields(v []*string) *TravelokaHotelOperationV2Request
	GetFields() []*string
	SetFrom(v string) *TravelokaHotelOperationV2Request
	GetFrom() *string
	SetLastUpdateTime(v string) *TravelokaHotelOperationV2Request
	GetLastUpdateTime() *string
	SetLocale(v string) *TravelokaHotelOperationV2Request
	GetLocale() *string
	SetProviderHotelIds(v []*string) *TravelokaHotelOperationV2Request
	GetProviderHotelIds() []*string
	SetTo(v string) *TravelokaHotelOperationV2Request
	GetTo() *string
}

type TravelokaHotelOperationV2Request struct {
	// example:
	//
	// ["ID","CN"]
	CountryISOs []*string `json:"countryISOs,omitempty" xml:"countryISOs,omitempty" type:"Repeated"`
	// example:
	//
	// ["property","rooms"]
	Fields []*string `json:"fields,omitempty" xml:"fields,omitempty" type:"Repeated"`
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
	ProviderHotelIds []*string `json:"providerHotelIds,omitempty" xml:"providerHotelIds,omitempty" type:"Repeated"`
	// example:
	//
	// 20
	To *string `json:"to,omitempty" xml:"to,omitempty"`
}

func (s TravelokaHotelOperationV2Request) String() string {
	return dara.Prettify(s)
}

func (s TravelokaHotelOperationV2Request) GoString() string {
	return s.String()
}

func (s *TravelokaHotelOperationV2Request) GetCountryISOs() []*string {
	return s.CountryISOs
}

func (s *TravelokaHotelOperationV2Request) GetFields() []*string {
	return s.Fields
}

func (s *TravelokaHotelOperationV2Request) GetFrom() *string {
	return s.From
}

func (s *TravelokaHotelOperationV2Request) GetLastUpdateTime() *string {
	return s.LastUpdateTime
}

func (s *TravelokaHotelOperationV2Request) GetLocale() *string {
	return s.Locale
}

func (s *TravelokaHotelOperationV2Request) GetProviderHotelIds() []*string {
	return s.ProviderHotelIds
}

func (s *TravelokaHotelOperationV2Request) GetTo() *string {
	return s.To
}

func (s *TravelokaHotelOperationV2Request) SetCountryISOs(v []*string) *TravelokaHotelOperationV2Request {
	s.CountryISOs = v
	return s
}

func (s *TravelokaHotelOperationV2Request) SetFields(v []*string) *TravelokaHotelOperationV2Request {
	s.Fields = v
	return s
}

func (s *TravelokaHotelOperationV2Request) SetFrom(v string) *TravelokaHotelOperationV2Request {
	s.From = &v
	return s
}

func (s *TravelokaHotelOperationV2Request) SetLastUpdateTime(v string) *TravelokaHotelOperationV2Request {
	s.LastUpdateTime = &v
	return s
}

func (s *TravelokaHotelOperationV2Request) SetLocale(v string) *TravelokaHotelOperationV2Request {
	s.Locale = &v
	return s
}

func (s *TravelokaHotelOperationV2Request) SetProviderHotelIds(v []*string) *TravelokaHotelOperationV2Request {
	s.ProviderHotelIds = v
	return s
}

func (s *TravelokaHotelOperationV2Request) SetTo(v string) *TravelokaHotelOperationV2Request {
	s.To = &v
	return s
}

func (s *TravelokaHotelOperationV2Request) Validate() error {
	return dara.Validate(s)
}
