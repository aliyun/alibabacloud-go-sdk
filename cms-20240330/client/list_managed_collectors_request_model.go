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
	// The maximum number of instances to return on the current page. Default value: 20. A value of 0 specifies the default value. A value greater than 100 is processed as 100.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// Filters instances by name. If this parameter is omitted, instances are not filtered by name.
	//
	// example:
	//
	// production-otel-collector
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination token. Do not specify this parameter in the first request. For subsequent requests, use the pagination token returned from the previous response, and keep the account, region, workspace, and filter conditions unchanged. An empty response indicates that no more pages exist. The example only demonstrates the encoding format. Do not construct the token in actual requests.
	//
	// example:
	//
	// MDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDAwMDptYy0wMTIzNDU2Nzg5YWJjZGVmMDEyMzQ1Njc4OWFiY2RlZg
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The instance status. Valid values: Creating, Running, Updating, Failed, Deleting, and Deleted. The status returned after an operation is accepted does not indicate that the asynchronous deployment or cleanup is complete.
	//
	// example:
	//
	// Running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the virtual private cloud (VPC). The VPC must be the same as that of the vSwitch and security group, and the region must match the instance region.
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
