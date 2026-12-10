// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListManagedCollectorsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListManagedCollectorsRequest
	GetMaxResults() *int32
	SetName(v string) *ListManagedCollectorsRequest
	GetName() *string
	SetNextToken(v string) *ListManagedCollectorsRequest
	GetNextToken() *string
	SetStatus(v string) *ListManagedCollectorsRequest
	GetStatus() *string
	SetVpcId(v string) *ListManagedCollectorsRequest
	GetVpcId() *string
}

type ListManagedCollectorsRequest struct {
	// The maximum number of instances to return per page. Default value: 20. A value of 0 indicates the default value. A value greater than 100 is treated as 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// Filters instances by name. If you omit this parameter, instances are not filtered by name.
	//
	// example:
	//
	// production-otel-collector
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination token. Do not specify this parameter in the first request. For subsequent requests, use the nextToken value returned from the previous response. Make sure that the account, region, workspace, and filter conditions remain the same. An empty response indicates that no more pages exist. The example only demonstrates the encoding format. Do not manually construct the token for actual requests.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDptYy0wMTIzNDU2Nzg5YWJjZGVmMDEyMzQ1Njc4OWFiY2RlZg
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The instance status. Valid values: Creating, Running, Updating, Failed, Deleting, and Deleted. A status returned after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the virtual private cloud (VPC). The VPC must be the same as the VPC to which the vSwitch and security group belong, and the region must be the same as the region of the instance.
	//
	// example:
	//
	// vpc-uf6abcdefghijklmnopqr
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s ListManagedCollectorsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListManagedCollectorsRequest) GoString() string {
	return s.String()
}

func (s *ListManagedCollectorsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListManagedCollectorsRequest) GetName() *string {
	return s.Name
}

func (s *ListManagedCollectorsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListManagedCollectorsRequest) GetStatus() *string {
	return s.Status
}

func (s *ListManagedCollectorsRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ListManagedCollectorsRequest) SetMaxResults(v int32) *ListManagedCollectorsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListManagedCollectorsRequest) SetName(v string) *ListManagedCollectorsRequest {
	s.Name = &v
	return s
}

func (s *ListManagedCollectorsRequest) SetNextToken(v string) *ListManagedCollectorsRequest {
	s.NextToken = &v
	return s
}

func (s *ListManagedCollectorsRequest) SetStatus(v string) *ListManagedCollectorsRequest {
	s.Status = &v
	return s
}

func (s *ListManagedCollectorsRequest) SetVpcId(v string) *ListManagedCollectorsRequest {
	s.VpcId = &v
	return s
}

func (s *ListManagedCollectorsRequest) Validate() error {
	return dara.Validate(s)
}
