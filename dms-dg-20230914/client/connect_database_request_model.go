// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConnectDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbName(v string) *ConnectDatabaseRequest
	GetDbName() *string
	SetDbPassword(v string) *ConnectDatabaseRequest
	GetDbPassword() *string
	SetDbType(v string) *ConnectDatabaseRequest
	GetDbType() *string
	SetDbUserName(v string) *ConnectDatabaseRequest
	GetDbUserName() *string
	SetGatewayId(v string) *ConnectDatabaseRequest
	GetGatewayId() *string
	SetHost(v string) *ConnectDatabaseRequest
	GetHost() *string
	SetPort(v int32) *ConnectDatabaseRequest
	GetPort() *int32
}

type ConnectDatabaseRequest struct {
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
	// 1234!2#%A****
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
	// test_usr
	DbUserName *string `json:"DbUserName,omitempty" xml:"DbUserName,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-58c36y906675****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The address used to access the database through the host where the gateway resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// 127.0.XX.XX
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The port used to access the database through the host where the gateway resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
}

func (s ConnectDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s ConnectDatabaseRequest) GoString() string {
	return s.String()
}

func (s *ConnectDatabaseRequest) GetDbName() *string {
	return s.DbName
}

func (s *ConnectDatabaseRequest) GetDbPassword() *string {
	return s.DbPassword
}

func (s *ConnectDatabaseRequest) GetDbType() *string {
	return s.DbType
}

func (s *ConnectDatabaseRequest) GetDbUserName() *string {
	return s.DbUserName
}

func (s *ConnectDatabaseRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *ConnectDatabaseRequest) GetHost() *string {
	return s.Host
}

func (s *ConnectDatabaseRequest) GetPort() *int32 {
	return s.Port
}

func (s *ConnectDatabaseRequest) SetDbName(v string) *ConnectDatabaseRequest {
	s.DbName = &v
	return s
}

func (s *ConnectDatabaseRequest) SetDbPassword(v string) *ConnectDatabaseRequest {
	s.DbPassword = &v
	return s
}

func (s *ConnectDatabaseRequest) SetDbType(v string) *ConnectDatabaseRequest {
	s.DbType = &v
	return s
}

func (s *ConnectDatabaseRequest) SetDbUserName(v string) *ConnectDatabaseRequest {
	s.DbUserName = &v
	return s
}

func (s *ConnectDatabaseRequest) SetGatewayId(v string) *ConnectDatabaseRequest {
	s.GatewayId = &v
	return s
}

func (s *ConnectDatabaseRequest) SetHost(v string) *ConnectDatabaseRequest {
	s.Host = &v
	return s
}

func (s *ConnectDatabaseRequest) SetPort(v int32) *ConnectDatabaseRequest {
	s.Port = &v
	return s
}

func (s *ConnectDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
