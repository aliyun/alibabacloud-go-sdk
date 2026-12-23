// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePdnsUdpIpSegmentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIpSegments(v []*DescribePdnsUdpIpSegmentsResponseBodyIpSegments) *DescribePdnsUdpIpSegmentsResponseBody
	GetIpSegments() []*DescribePdnsUdpIpSegmentsResponseBodyIpSegments
	SetPageNumber(v int64) *DescribePdnsUdpIpSegmentsResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribePdnsUdpIpSegmentsResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *DescribePdnsUdpIpSegmentsResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribePdnsUdpIpSegmentsResponseBody
	GetTotalCount() *int64
	SetTotalPages(v string) *DescribePdnsUdpIpSegmentsResponseBody
	GetTotalPages() *string
}

type DescribePdnsUdpIpSegmentsResponseBody struct {
	// The list of IP address segments.
	IpSegments []*DescribePdnsUdpIpSegmentsResponseBodyIpSegments `json:"IpSegments,omitempty" xml:"IpSegments,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 2
	PageSize *int64 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 536E9CAD-DB30-4647-AC87-AA5CC38C5382
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 3
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The total number of pages.
	//
	// example:
	//
	// 1
	TotalPages *string `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s DescribePdnsUdpIpSegmentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsUdpIpSegmentsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) GetIpSegments() []*DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	return s.IpSegments
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) GetTotalPages() *string {
	return s.TotalPages
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) SetIpSegments(v []*DescribePdnsUdpIpSegmentsResponseBodyIpSegments) *DescribePdnsUdpIpSegmentsResponseBody {
	s.IpSegments = v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) SetPageNumber(v int64) *DescribePdnsUdpIpSegmentsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) SetPageSize(v int64) *DescribePdnsUdpIpSegmentsResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) SetRequestId(v string) *DescribePdnsUdpIpSegmentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) SetTotalCount(v int64) *DescribePdnsUdpIpSegmentsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) SetTotalPages(v string) *DescribePdnsUdpIpSegmentsResponseBody {
	s.TotalPages = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBody) Validate() error {
	if s.IpSegments != nil {
		for _, item := range s.IpSegments {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePdnsUdpIpSegmentsResponseBodyIpSegments struct {
	// The creation time.
	//
	// example:
	//
	// 2025-04-30 19:08:23
	CreateDate *string `json:"CreateDate,omitempty" xml:"CreateDate,omitempty"`
	// The creation UNIX timestamp.
	//
	// example:
	//
	// 1718092411000
	CreateTimestamp *int64 `json:"CreateTimestamp,omitempty" xml:"CreateTimestamp,omitempty"`
	// The record ID.
	//
	// example:
	//
	// 210910498000011
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The IP address.
	//
	// example:
	//
	// 39.165.97.159
	Ip *string `json:"Ip,omitempty" xml:"Ip,omitempty"`
	// The subnet mask.
	//
	// example:
	//
	// MD5
	Mask *int64 `json:"Mask,omitempty" xml:"Mask,omitempty"`
	// The name of the IP address segment.
	//
	// example:
	//
	// ali
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The SecretKey for the UDP access IP address segment configuration.
	//
	// example:
	//
	// 5cpxVpnSA-whK0lZzdfVJg
	SecretKey *string `json:"SecretKey,omitempty" xml:"SecretKey,omitempty"`
	// The status of the IP address segment. Valid values:
	//
	// - **active**: active.
	//
	// - **inuse**: in use.
	//
	// example:
	//
	// finacialLocked
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2025-05-30 20:08:23
	UpdateDate *string `json:"UpdateDate,omitempty" xml:"UpdateDate,omitempty"`
}

func (s DescribePdnsUdpIpSegmentsResponseBodyIpSegments) String() string {
	return dara.Prettify(s)
}

func (s DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GoString() string {
	return s.String()
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetCreateDate() *string {
	return s.CreateDate
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetId() *string {
	return s.Id
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetIp() *string {
	return s.Ip
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetMask() *int64 {
	return s.Mask
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetName() *string {
	return s.Name
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetSecretKey() *string {
	return s.SecretKey
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetState() *string {
	return s.State
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) GetUpdateDate() *string {
	return s.UpdateDate
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetCreateDate(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.CreateDate = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetCreateTimestamp(v int64) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.CreateTimestamp = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetId(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.Id = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetIp(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.Ip = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetMask(v int64) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.Mask = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetName(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.Name = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetSecretKey(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.SecretKey = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetState(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.State = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) SetUpdateDate(v string) *DescribePdnsUdpIpSegmentsResponseBodyIpSegments {
	s.UpdateDate = &v
	return s
}

func (s *DescribePdnsUdpIpSegmentsResponseBodyIpSegments) Validate() error {
	return dara.Validate(s)
}
