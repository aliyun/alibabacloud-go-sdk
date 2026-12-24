// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDatabaseAccessPointRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbInstanceId(v string) *ListDatabaseAccessPointRequest
	GetDbInstanceId() *string
	SetGatewayId(v string) *ListDatabaseAccessPointRequest
	GetGatewayId() *string
	SetHost(v string) *ListDatabaseAccessPointRequest
	GetHost() *string
	SetPageNumber(v string) *ListDatabaseAccessPointRequest
	GetPageNumber() *string
	SetPageSize(v string) *ListDatabaseAccessPointRequest
	GetPageSize() *string
	SetPort(v int32) *ListDatabaseAccessPointRequest
	GetPort() *int32
	SetRegionId(v string) *ListDatabaseAccessPointRequest
	GetRegionId() *string
	SetSearchKey(v string) *ListDatabaseAccessPointRequest
	GetSearchKey() *string
	SetVpcId(v string) *ListDatabaseAccessPointRequest
	GetVpcId() *string
}

type ListDatabaseAccessPointRequest struct {
	// The database instance ID.
	//
	// example:
	//
	// dg-db-n2a285spnpy3****
	DbInstanceId *string `json:"DbInstanceId,omitempty" xml:"DbInstanceId,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The address used to access the database through the host where the gateway resides.
	//
	// example:
	//
	// 127.0.XX.XX
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *string `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *string `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The port used to access the database through the host where the gateway resides.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The search keyword.
	//
	// example:
	//
	// gateway
	SearchKey *string `json:"SearchKey,omitempty" xml:"SearchKey,omitempty"`
	// The ID of the VPC where the database access point is located.
	//
	// example:
	//
	// vpc-wz9c473cmu2gg7i7l****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
}

func (s ListDatabaseAccessPointRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDatabaseAccessPointRequest) GoString() string {
	return s.String()
}

func (s *ListDatabaseAccessPointRequest) GetDbInstanceId() *string {
	return s.DbInstanceId
}

func (s *ListDatabaseAccessPointRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ListDatabaseAccessPointRequest) GetHost() *string {
	return s.Host
}

func (s *ListDatabaseAccessPointRequest) GetPageNumber() *string {
	return s.PageNumber
}

func (s *ListDatabaseAccessPointRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *ListDatabaseAccessPointRequest) GetPort() *int32 {
	return s.Port
}

func (s *ListDatabaseAccessPointRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDatabaseAccessPointRequest) GetSearchKey() *string {
	return s.SearchKey
}

func (s *ListDatabaseAccessPointRequest) GetVpcId() *string {
	return s.VpcId
}

func (s *ListDatabaseAccessPointRequest) SetDbInstanceId(v string) *ListDatabaseAccessPointRequest {
	s.DbInstanceId = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetGatewayId(v string) *ListDatabaseAccessPointRequest {
	s.GatewayId = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetHost(v string) *ListDatabaseAccessPointRequest {
	s.Host = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetPageNumber(v string) *ListDatabaseAccessPointRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetPageSize(v string) *ListDatabaseAccessPointRequest {
	s.PageSize = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetPort(v int32) *ListDatabaseAccessPointRequest {
	s.Port = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetRegionId(v string) *ListDatabaseAccessPointRequest {
	s.RegionId = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetSearchKey(v string) *ListDatabaseAccessPointRequest {
	s.SearchKey = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) SetVpcId(v string) *ListDatabaseAccessPointRequest {
	s.VpcId = &v
	return s
}

func (s *ListDatabaseAccessPointRequest) Validate() error {
	return dara.Validate(s)
}
