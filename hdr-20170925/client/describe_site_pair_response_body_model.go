// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSitePairResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeSitePairResponseBody
	GetCode() *string
	SetCreatedTime(v int64) *DescribeSitePairResponseBody
	GetCreatedTime() *int64
	SetMessage(v string) *DescribeSitePairResponseBody
	GetMessage() *string
	SetPrimarySiteId(v string) *DescribeSitePairResponseBody
	GetPrimarySiteId() *string
	SetPrimarySiteName(v string) *DescribeSitePairResponseBody
	GetPrimarySiteName() *string
	SetRequestId(v string) *DescribeSitePairResponseBody
	GetRequestId() *string
	SetSecondarySiteId(v string) *DescribeSitePairResponseBody
	GetSecondarySiteId() *string
	SetSecondarySiteName(v string) *DescribeSitePairResponseBody
	GetSecondarySiteName() *string
	SetSitePairId(v string) *DescribeSitePairResponseBody
	GetSitePairId() *string
	SetSitePairType(v string) *DescribeSitePairResponseBody
	GetSitePairType() *string
	SetSuccess(v bool) *DescribeSitePairResponseBody
	GetSuccess() *bool
	SetVersion(v string) *DescribeSitePairResponseBody
	GetVersion() *string
}

type DescribeSitePairResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 1637293095
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The primary site ID.
	//
	// example:
	//
	// si-0001jntih0phb0i2w1ya
	PrimarySiteId *string `json:"PrimarySiteId,omitempty" xml:"PrimarySiteId,omitempty"`
	// The primary site name.
	//
	// example:
	//
	// Hangzhou Zone F
	PrimarySiteName *string `json:"PrimarySiteName,omitempty" xml:"PrimarySiteName,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 700F1972-16A2-5639-A937-D2A6D61557B8
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The secondary site ID.
	//
	// example:
	//
	// si-0007rvzart0a2wpup82m
	SecondarySiteId *string `json:"SecondarySiteId,omitempty" xml:"SecondarySiteId,omitempty"`
	// The secondary site name.
	//
	// example:
	//
	// Hangzhou Zone D
	SecondarySiteName *string `json:"SecondarySiteName,omitempty" xml:"SecondarySiteName,omitempty"`
	// The site pair ID.
	//
	// example:
	//
	// s-000j6lhiuvdqakqa6k7l
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
	// The site pair type.
	//
	// example:
	//
	// cloud2cloud
	SitePairType *string `json:"SitePairType,omitempty" xml:"SitePairType,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The version number.
	//
	// example:
	//
	// 3.7.3
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s DescribeSitePairResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSitePairResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSitePairResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeSitePairResponseBody) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeSitePairResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSitePairResponseBody) GetPrimarySiteId() *string {
	return s.PrimarySiteId
}

func (s *DescribeSitePairResponseBody) GetPrimarySiteName() *string {
	return s.PrimarySiteName
}

func (s *DescribeSitePairResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSitePairResponseBody) GetSecondarySiteId() *string {
	return s.SecondarySiteId
}

func (s *DescribeSitePairResponseBody) GetSecondarySiteName() *string {
	return s.SecondarySiteName
}

func (s *DescribeSitePairResponseBody) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeSitePairResponseBody) GetSitePairType() *string {
	return s.SitePairType
}

func (s *DescribeSitePairResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSitePairResponseBody) GetVersion() *string {
	return s.Version
}

func (s *DescribeSitePairResponseBody) SetCode(v string) *DescribeSitePairResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetCreatedTime(v int64) *DescribeSitePairResponseBody {
	s.CreatedTime = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetMessage(v string) *DescribeSitePairResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetPrimarySiteId(v string) *DescribeSitePairResponseBody {
	s.PrimarySiteId = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetPrimarySiteName(v string) *DescribeSitePairResponseBody {
	s.PrimarySiteName = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetRequestId(v string) *DescribeSitePairResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetSecondarySiteId(v string) *DescribeSitePairResponseBody {
	s.SecondarySiteId = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetSecondarySiteName(v string) *DescribeSitePairResponseBody {
	s.SecondarySiteName = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetSitePairId(v string) *DescribeSitePairResponseBody {
	s.SitePairId = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetSitePairType(v string) *DescribeSitePairResponseBody {
	s.SitePairType = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetSuccess(v bool) *DescribeSitePairResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSitePairResponseBody) SetVersion(v string) *DescribeSitePairResponseBody {
	s.Version = &v
	return s
}

func (s *DescribeSitePairResponseBody) Validate() error {
	return dara.Validate(s)
}
