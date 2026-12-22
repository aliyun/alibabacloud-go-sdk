// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLogServiceStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDomainStatus(v []*DescribeLogServiceStatusResponseBodyDomainStatus) *DescribeLogServiceStatusResponseBody
	GetDomainStatus() []*DescribeLogServiceStatusResponseBodyDomainStatus
	SetRequestId(v string) *DescribeLogServiceStatusResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeLogServiceStatusResponseBody
	GetTotalCount() *int32
}

type DescribeLogServiceStatusResponseBody struct {
	// The log collection status of the domain names, indicating whether log collection is enabled.
	DomainStatus []*DescribeLogServiceStatusResponseBodyDomainStatus `json:"DomainStatus,omitempty" xml:"DomainStatus,omitempty" type:"Repeated"`
	// The ID of the request.
	//
	// example:
	//
	// D7861F61-5B61-46CE-A47C-6B19****5EB0
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of returned entries.
	//
	// example:
	//
	// 63
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeLogServiceStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogServiceStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeLogServiceStatusResponseBody) GetDomainStatus() []*DescribeLogServiceStatusResponseBodyDomainStatus {
	return s.DomainStatus
}

func (s *DescribeLogServiceStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeLogServiceStatusResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeLogServiceStatusResponseBody) SetDomainStatus(v []*DescribeLogServiceStatusResponseBodyDomainStatus) *DescribeLogServiceStatusResponseBody {
	s.DomainStatus = v
	return s
}

func (s *DescribeLogServiceStatusResponseBody) SetRequestId(v string) *DescribeLogServiceStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeLogServiceStatusResponseBody) SetTotalCount(v int32) *DescribeLogServiceStatusResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeLogServiceStatusResponseBody) Validate() error {
	if s.DomainStatus != nil {
		for _, item := range s.DomainStatus {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeLogServiceStatusResponseBodyDomainStatus struct {
	// The domain name.
	//
	// example:
	//
	// www.aliyun.com
	Domain *string `json:"Domain,omitempty" xml:"Domain,omitempty"`
	// Indicates whether log collection is enabled for the domain name. Valid values:
	//
	// - **1**: enabled.
	//
	// - **0**: disabled.
	//
	// example:
	//
	// 1
	SlsLogActive *int32 `json:"SlsLogActive,omitempty" xml:"SlsLogActive,omitempty"`
}

func (s DescribeLogServiceStatusResponseBodyDomainStatus) String() string {
	return dara.Prettify(s)
}

func (s DescribeLogServiceStatusResponseBodyDomainStatus) GoString() string {
	return s.String()
}

func (s *DescribeLogServiceStatusResponseBodyDomainStatus) GetDomain() *string {
	return s.Domain
}

func (s *DescribeLogServiceStatusResponseBodyDomainStatus) GetSlsLogActive() *int32 {
	return s.SlsLogActive
}

func (s *DescribeLogServiceStatusResponseBodyDomainStatus) SetDomain(v string) *DescribeLogServiceStatusResponseBodyDomainStatus {
	s.Domain = &v
	return s
}

func (s *DescribeLogServiceStatusResponseBodyDomainStatus) SetSlsLogActive(v int32) *DescribeLogServiceStatusResponseBodyDomainStatus {
	s.SlsLogActive = &v
	return s
}

func (s *DescribeLogServiceStatusResponseBodyDomainStatus) Validate() error {
	return dara.Validate(s)
}
