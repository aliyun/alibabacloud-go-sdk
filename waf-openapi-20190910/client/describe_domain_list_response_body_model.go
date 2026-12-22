// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDomainListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomainNames(v []*string) *DescribeDomainListResponseBody
	GetDomainNames() []*string
	SetRequestId(v string) *DescribeDomainListResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeDomainListResponseBody
	GetTotalCount() *int32
}

type DescribeDomainListResponseBody struct {
	// The domain names returned.
	DomainNames []*string `json:"DomainNames,omitempty" xml:"DomainNames,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// 592E866F-6C05-4E7C-81DE-B4D8E86B91EF
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of domain names returned.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeDomainListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDomainListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDomainListResponseBody) GetDomainNames() []*string {
	return s.DomainNames
}

func (s *DescribeDomainListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDomainListResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeDomainListResponseBody) SetDomainNames(v []*string) *DescribeDomainListResponseBody {
	s.DomainNames = v
	return s
}

func (s *DescribeDomainListResponseBody) SetRequestId(v string) *DescribeDomainListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDomainListResponseBody) SetTotalCount(v int32) *DescribeDomainListResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeDomainListResponseBody) Validate() error {
	return dara.Validate(s)
}
