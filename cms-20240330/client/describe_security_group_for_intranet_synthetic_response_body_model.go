// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSecurityGroupForIntranetSyntheticResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMessage(v string) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetMessage() *string
	SetPageNumber(v int64) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetPageNumber() *int64
	SetPageSize(v int64) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetPageSize() *int64
	SetRequestId(v string) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetRequestId() *string
	SetSecurityGroups(v []*DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetSecurityGroups() []*DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups
	SetSuccess(v bool) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *DescribeSecurityGroupForIntranetSyntheticResponseBody
	GetTotalCount() *int64
}

type DescribeSecurityGroupForIntranetSyntheticResponseBody struct {
	// The message returned by the API operation.
	//
	// example:
	//
	// successful
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The page number of the returned results. The page number for aggregated results is 1.
	//
	// example:
	//
	// 1
	PageNumber *int64 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries per page for paginated responses. The number of security groups returned in the current response for aggregated responses.
	//
	// example:
	//
	// 10
	PageSize *int64 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 12A3B45C-D678-4012-ABC3-456D7E8901FA
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of unmanaged security groups that meet the query conditions. Each item includes the security group ID and name.
	SecurityGroups []*DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups `json:"securityGroups,omitempty" xml:"securityGroups,omitempty" type:"Repeated"`
	// The result status returned by the API operation. A value of `true` indicates success, and a value of `false` indicates failure.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of security groups in the ECS query results for paginated responses. The total number of security groups returned in the current response for aggregated responses.
	//
	// example:
	//
	// 1
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s DescribeSecurityGroupForIntranetSyntheticResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityGroupForIntranetSyntheticResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetPageSize() *int64 {
	return s.PageSize
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetSecurityGroups() []*DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups {
	return s.SecurityGroups
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetMessage(v string) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetPageNumber(v int64) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetPageSize(v int64) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetRequestId(v string) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetSecurityGroups(v []*DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.SecurityGroups = v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetSuccess(v bool) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) SetTotalCount(v int64) *DescribeSecurityGroupForIntranetSyntheticResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBody) Validate() error {
	if s.SecurityGroups != nil {
		for _, item := range s.SecurityGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups struct {
	// The ID of the security group.
	//
	// example:
	//
	// sg-bp67acfmxazb4p****
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The name of the security group.
	//
	// example:
	//
	// SGTestName
	SecurityGroupName *string `json:"securityGroupName,omitempty" xml:"securityGroupName,omitempty"`
}

func (s DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) GoString() string {
	return s.String()
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) GetSecurityGroupName() *string {
	return s.SecurityGroupName
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) SetSecurityGroupId(v string) *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups {
	s.SecurityGroupId = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) SetSecurityGroupName(v string) *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups {
	s.SecurityGroupName = &v
	return s
}

func (s *DescribeSecurityGroupForIntranetSyntheticResponseBodySecurityGroups) Validate() error {
	return dara.Validate(s)
}
