// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserDatabasesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbType(v string) *GetUserDatabasesRequest
	GetDbType() *string
	SetGatewayId(v string) *GetUserDatabasesRequest
	GetGatewayId() *string
	SetHost(v string) *GetUserDatabasesRequest
	GetHost() *string
	SetInstanceId(v string) *GetUserDatabasesRequest
	GetInstanceId() *string
	SetPageNumber(v string) *GetUserDatabasesRequest
	GetPageNumber() *string
	SetPageSize(v string) *GetUserDatabasesRequest
	GetPageSize() *string
	SetPort(v int32) *GetUserDatabasesRequest
	GetPort() *int32
	SetRegionId(v string) *GetUserDatabasesRequest
	GetRegionId() *string
	SetSearchKey(v string) *GetUserDatabasesRequest
	GetSearchKey() *string
}

type GetUserDatabasesRequest struct {
	// The database type.
	//
	// example:
	//
	// MYSQL
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The gateway ID.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The address used to access the database through the gateway host.
	//
	// example:
	//
	// 127.0.XX.XX
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The database instance ID.
	//
	// example:
	//
	// db-22h1qa9d452f****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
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
	// The port used to access the database through the gateway host.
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
}

func (s GetUserDatabasesRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserDatabasesRequest) GoString() string {
	return s.String()
}

func (s *GetUserDatabasesRequest) GetDbType() *string {
	return s.DbType
}

func (s *GetUserDatabasesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *GetUserDatabasesRequest) GetHost() *string {
	return s.Host
}

func (s *GetUserDatabasesRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetUserDatabasesRequest) GetPageNumber() *string {
	return s.PageNumber
}

func (s *GetUserDatabasesRequest) GetPageSize() *string {
	return s.PageSize
}

func (s *GetUserDatabasesRequest) GetPort() *int32 {
	return s.Port
}

func (s *GetUserDatabasesRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetUserDatabasesRequest) GetSearchKey() *string {
	return s.SearchKey
}

func (s *GetUserDatabasesRequest) SetDbType(v string) *GetUserDatabasesRequest {
	s.DbType = &v
	return s
}

func (s *GetUserDatabasesRequest) SetGatewayId(v string) *GetUserDatabasesRequest {
	s.GatewayId = &v
	return s
}

func (s *GetUserDatabasesRequest) SetHost(v string) *GetUserDatabasesRequest {
	s.Host = &v
	return s
}

func (s *GetUserDatabasesRequest) SetInstanceId(v string) *GetUserDatabasesRequest {
	s.InstanceId = &v
	return s
}

func (s *GetUserDatabasesRequest) SetPageNumber(v string) *GetUserDatabasesRequest {
	s.PageNumber = &v
	return s
}

func (s *GetUserDatabasesRequest) SetPageSize(v string) *GetUserDatabasesRequest {
	s.PageSize = &v
	return s
}

func (s *GetUserDatabasesRequest) SetPort(v int32) *GetUserDatabasesRequest {
	s.Port = &v
	return s
}

func (s *GetUserDatabasesRequest) SetRegionId(v string) *GetUserDatabasesRequest {
	s.RegionId = &v
	return s
}

func (s *GetUserDatabasesRequest) SetSearchKey(v string) *GetUserDatabasesRequest {
	s.SearchKey = &v
	return s
}

func (s *GetUserDatabasesRequest) Validate() error {
	return dara.Validate(s)
}
