// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVpcForIntranetSyntheticResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *DescribeVpcForIntranetSyntheticResponseBody
	GetMessage() *string
	SetPageNumber(v int64) *DescribeVpcForIntranetSyntheticResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeVpcForIntranetSyntheticResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *DescribeVpcForIntranetSyntheticResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeVpcForIntranetSyntheticResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeVpcForIntranetSyntheticResponseBody
	GetTotalCount() *int64
	SetVpcs(v []*DescribeVpcForIntranetSyntheticResponseBodyVpcs) *DescribeVpcForIntranetSyntheticResponseBody
	GetVpcs() []*DescribeVpcForIntranetSyntheticResponseBodyVpcs
}

type DescribeVpcForIntranetSyntheticResponseBody struct {
	// The description of the processing result for this request.
	//
	// example:
	//
	// successful
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The page number of the current query result. When queryAll is set to true, the page number of the merged result is 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The page size of the current query result. When queryAll is set to true, this value indicates the number of VPCs returned in the merged result.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 4A1E9D3C-7B20-4F62-9450-3C4E8D7A1F2B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was processed successfully. Valid values:
	//
	// - true: The request was processed successfully.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of VPCs that meet the query conditions. When queryAll is set to true, this value indicates the number of VPCs returned in the merged result.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
	// The list of virtual private clouds (VPCs) returned by the query. Each item includes the VPC ID and name.
	Vpcs []*DescribeVpcForIntranetSyntheticResponseBodyVpcs `json:"vpcs,omitempty" xml:"vpcs,omitempty" type:"Repeated"`
}

func (s DescribeVpcForIntranetSyntheticResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeVpcForIntranetSyntheticResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) GetVpcs() []*DescribeVpcForIntranetSyntheticResponseBodyVpcs {
	return s.Vpcs
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetMessage(v string) *DescribeVpcForIntranetSyntheticResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetPageNumber(v int64) *DescribeVpcForIntranetSyntheticResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetPageSize(v int64) *DescribeVpcForIntranetSyntheticResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetRequestId(v string) *DescribeVpcForIntranetSyntheticResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetSuccess(v bool) *DescribeVpcForIntranetSyntheticResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetTotalCount(v int64) *DescribeVpcForIntranetSyntheticResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) SetVpcs(v []*DescribeVpcForIntranetSyntheticResponseBodyVpcs) *DescribeVpcForIntranetSyntheticResponseBody {
	s.Vpcs = v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBody) Validate() error {
	if s.Vpcs != nil {
		for _, item := range s.Vpcs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeVpcForIntranetSyntheticResponseBodyVpcs struct {
	// The ID of the returned virtual private cloud (VPC).
	//
	// example:
	//
	// vpc-bp1k7m3n9p2q4r6s8t0uv
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
	// The name of the returned virtual private cloud (VPC).
	//
	// example:
	//
	// vpc1
	VpcName *string `json:"vpcName,omitempty" xml:"vpcName,omitempty"`
}

func (s DescribeVpcForIntranetSyntheticResponseBodyVpcs) String() string {
	return dara.Prettify(s)
}

func (s DescribeVpcForIntranetSyntheticResponseBodyVpcs) GoString() string {
	return s.String()
}

func (s *DescribeVpcForIntranetSyntheticResponseBodyVpcs) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeVpcForIntranetSyntheticResponseBodyVpcs) GetVpcName() *string {
	return s.VpcName
}

func (s *DescribeVpcForIntranetSyntheticResponseBodyVpcs) SetVpcId(v string) *DescribeVpcForIntranetSyntheticResponseBodyVpcs {
	s.VpcId = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBodyVpcs) SetVpcName(v string) *DescribeVpcForIntranetSyntheticResponseBodyVpcs {
	s.VpcName = &v
	return s
}

func (s *DescribeVpcForIntranetSyntheticResponseBodyVpcs) Validate() error {
	return dara.Validate(s)
}
