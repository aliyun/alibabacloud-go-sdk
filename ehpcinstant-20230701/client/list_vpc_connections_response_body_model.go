// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcConnectionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPageNumber(v int32) *ListVpcConnectionsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListVpcConnectionsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListVpcConnectionsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListVpcConnectionsResponseBody
	GetTotalCount() *int32
	SetVpcConnections(v []*ListVpcConnectionsResponseBodyVpcConnections) *ListVpcConnectionsResponseBody
	GetVpcConnections() []*ListVpcConnectionsResponseBodyVpcConnections
}

type ListVpcConnectionsResponseBody struct {
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 50
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 896D338C-E4F4-41EC-A154-D605E5DE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that meet the request conditions. This parameter is optional and is not returned by default.
	//
	// example:
	//
	// 40
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The array of network connections.
	VpcConnections []*ListVpcConnectionsResponseBodyVpcConnections `json:"VpcConnections,omitempty" xml:"VpcConnections,omitempty" type:"Repeated"`
}

func (s ListVpcConnectionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListVpcConnectionsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVpcConnectionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListVpcConnectionsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListVpcConnectionsResponseBody) GetVpcConnections() []*ListVpcConnectionsResponseBodyVpcConnections {
	return s.VpcConnections
}

func (s *ListVpcConnectionsResponseBody) SetPageNumber(v int32) *ListVpcConnectionsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListVpcConnectionsResponseBody) SetPageSize(v int32) *ListVpcConnectionsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListVpcConnectionsResponseBody) SetRequestId(v string) *ListVpcConnectionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListVpcConnectionsResponseBody) SetTotalCount(v int32) *ListVpcConnectionsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListVpcConnectionsResponseBody) SetVpcConnections(v []*ListVpcConnectionsResponseBodyVpcConnections) *ListVpcConnectionsResponseBody {
	s.VpcConnections = v
	return s
}

func (s *ListVpcConnectionsResponseBody) Validate() error {
	if s.VpcConnections != nil {
		for _, item := range s.VpcConnections {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListVpcConnectionsResponseBodyVpcConnections struct {
	// The creation time of the network connection.
	//
	// example:
	//
	// 2026-11-25 16:25:31
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the network connection.
	//
	// example:
	//
	// connection1
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The VPC information on the managed side.
	ManagedVpc *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc `json:"ManagedVpc,omitempty" xml:"ManagedVpc,omitempty" type:"Struct"`
	// The name of the network connection.
	//
	// example:
	//
	// vpcconnection
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the network connection.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The update time of the network connection.
	//
	// example:
	//
	// 2026-11-25 16:25:31
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
	// The VPC information on the user side.
	UserVpc *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc `json:"UserVpc,omitempty" xml:"UserVpc,omitempty" type:"Struct"`
	// The ID of the network connection.
	//
	// example:
	//
	// vc-xxx
	VpcConnectionId *string `json:"VpcConnectionId,omitempty" xml:"VpcConnectionId,omitempty"`
}

func (s ListVpcConnectionsResponseBodyVpcConnections) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsResponseBodyVpcConnections) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetDescription() *string {
	return s.Description
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetManagedVpc() *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc {
	return s.ManagedVpc
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetName() *string {
	return s.Name
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetStatus() *string {
	return s.Status
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetUserVpc() *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc {
	return s.UserVpc
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) GetVpcConnectionId() *string {
	return s.VpcConnectionId
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetCreateTime(v string) *ListVpcConnectionsResponseBodyVpcConnections {
	s.CreateTime = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetDescription(v string) *ListVpcConnectionsResponseBodyVpcConnections {
	s.Description = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetManagedVpc(v *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) *ListVpcConnectionsResponseBodyVpcConnections {
	s.ManagedVpc = v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetName(v string) *ListVpcConnectionsResponseBodyVpcConnections {
	s.Name = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetStatus(v string) *ListVpcConnectionsResponseBodyVpcConnections {
	s.Status = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetUpdateTime(v string) *ListVpcConnectionsResponseBodyVpcConnections {
	s.UpdateTime = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetUserVpc(v *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) *ListVpcConnectionsResponseBodyVpcConnections {
	s.UserVpc = v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) SetVpcConnectionId(v string) *ListVpcConnectionsResponseBodyVpcConnections {
	s.VpcConnectionId = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnections) Validate() error {
	if s.ManagedVpc != nil {
		if err := s.ManagedVpc.Validate(); err != nil {
			return err
		}
	}
	if s.UserVpc != nil {
		if err := s.UserVpc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc struct {
	// The CIDR block of the managed VPC.
	//
	// example:
	//
	// 10.0.0.0/8
	VpcCidr *string `json:"VpcCidr,omitempty" xml:"VpcCidr,omitempty"`
	// The ID of the managed VPC.
	//
	// example:
	//
	// vpc-xxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) GetVpcCidr() *string {
	return s.VpcCidr
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) GetVpcId() *string {
	return s.VpcId
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) SetVpcCidr(v string) *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc {
	s.VpcCidr = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) SetVpcId(v string) *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc {
	s.VpcId = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsManagedVpc) Validate() error {
	return dara.Validate(s)
}

type ListVpcConnectionsResponseBodyVpcConnectionsUserVpc struct {
	// The CIDR block of the user VPC.
	//
	// example:
	//
	// 10.0.0.0/8
	VpcCidr *string `json:"VpcCidr,omitempty" xml:"VpcCidr,omitempty"`
	// The ID of the user VPC.
	//
	// example:
	//
	// vpc-xxx
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) String() string {
	return dara.Prettify(s)
}

func (s ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) GoString() string {
	return s.String()
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) GetVpcCidr() *string {
	return s.VpcCidr
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) GetVpcId() *string {
	return s.VpcId
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) SetVpcCidr(v string) *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc {
	s.VpcCidr = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) SetVpcId(v string) *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc {
	s.VpcId = &v
	return s
}

func (s *ListVpcConnectionsResponseBodyVpcConnectionsUserVpc) Validate() error {
	return dara.Validate(s)
}
