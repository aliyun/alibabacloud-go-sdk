// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *RetryDatabaseRequest
	GetClientToken() *string
	SetDbDescription(v string) *RetryDatabaseRequest
	GetDbDescription() *string
	SetDbName(v string) *RetryDatabaseRequest
	GetDbName() *string
	SetDbPassword(v string) *RetryDatabaseRequest
	GetDbPassword() *string
	SetDbType(v string) *RetryDatabaseRequest
	GetDbType() *string
	SetDbUserName(v string) *RetryDatabaseRequest
	GetDbUserName() *string
	SetGatewayId(v string) *RetryDatabaseRequest
	GetGatewayId() *string
	SetHost(v string) *RetryDatabaseRequest
	GetHost() *string
	SetPort(v int32) *RetryDatabaseRequest
	GetPort() *int32
	SetRegionId(v string) *RetryDatabaseRequest
	GetRegionId() *string
}

type RetryDatabaseRequest struct {
	// A client-generated token to ensure the idempotence of the request. The token must be unique across requests and is case-sensitive. It can contain up to 64 ASCII characters.
	//
	// example:
	//
	// demo-request-20261109-0001
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The description of the database.
	//
	// example:
	//
	// test
	DbDescription *string `json:"DbDescription,omitempty" xml:"DbDescription,omitempty"`
	// The name of the database.
	//
	// example:
	//
	// test
	DbName *string `json:"DbName,omitempty" xml:"DbName,omitempty"`
	// The password used to access the database.
	//
	// example:
	//
	// HongRui****
	DbPassword *string `json:"DbPassword,omitempty" xml:"DbPassword,omitempty"`
	// The type of the database.
	//
	// example:
	//
	// MYSQL
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The username used to access the database.
	//
	// example:
	//
	// test
	DbUserName *string `json:"DbUserName,omitempty" xml:"DbUserName,omitempty"`
	// The ID of the database gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-nmz841r7b681****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The hostname or IP address of the database.
	//
	// This parameter is required.
	//
	// example:
	//
	// 127.0.XX.XX
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The port number of the database.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The ID of the region.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s RetryDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s RetryDatabaseRequest) GoString() string {
	return s.String()
}

func (s *RetryDatabaseRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RetryDatabaseRequest) GetDbDescription() *string {
	return s.DbDescription
}

func (s *RetryDatabaseRequest) GetDbName() *string {
	return s.DbName
}

func (s *RetryDatabaseRequest) GetDbPassword() *string {
	return s.DbPassword
}

func (s *RetryDatabaseRequest) GetDbType() *string {
	return s.DbType
}

func (s *RetryDatabaseRequest) GetDbUserName() *string {
	return s.DbUserName
}

func (s *RetryDatabaseRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *RetryDatabaseRequest) GetHost() *string {
	return s.Host
}

func (s *RetryDatabaseRequest) GetPort() *int32 {
	return s.Port
}

func (s *RetryDatabaseRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *RetryDatabaseRequest) SetClientToken(v string) *RetryDatabaseRequest {
	s.ClientToken = &v
	return s
}

func (s *RetryDatabaseRequest) SetDbDescription(v string) *RetryDatabaseRequest {
	s.DbDescription = &v
	return s
}

func (s *RetryDatabaseRequest) SetDbName(v string) *RetryDatabaseRequest {
	s.DbName = &v
	return s
}

func (s *RetryDatabaseRequest) SetDbPassword(v string) *RetryDatabaseRequest {
	s.DbPassword = &v
	return s
}

func (s *RetryDatabaseRequest) SetDbType(v string) *RetryDatabaseRequest {
	s.DbType = &v
	return s
}

func (s *RetryDatabaseRequest) SetDbUserName(v string) *RetryDatabaseRequest {
	s.DbUserName = &v
	return s
}

func (s *RetryDatabaseRequest) SetGatewayId(v string) *RetryDatabaseRequest {
	s.GatewayId = &v
	return s
}

func (s *RetryDatabaseRequest) SetHost(v string) *RetryDatabaseRequest {
	s.Host = &v
	return s
}

func (s *RetryDatabaseRequest) SetPort(v int32) *RetryDatabaseRequest {
	s.Port = &v
	return s
}

func (s *RetryDatabaseRequest) SetRegionId(v string) *RetryDatabaseRequest {
	s.RegionId = &v
	return s
}

func (s *RetryDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
