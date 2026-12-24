// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *AddDatabaseRequest
	GetClientToken() *string
	SetDbDescription(v string) *AddDatabaseRequest
	GetDbDescription() *string
	SetDbName(v string) *AddDatabaseRequest
	GetDbName() *string
	SetDbPassword(v string) *AddDatabaseRequest
	GetDbPassword() *string
	SetDbType(v string) *AddDatabaseRequest
	GetDbType() *string
	SetDbUserName(v string) *AddDatabaseRequest
	GetDbUserName() *string
	SetGatewayId(v string) *AddDatabaseRequest
	GetGatewayId() *string
	SetHost(v string) *AddDatabaseRequest
	GetHost() *string
	SetPort(v int32) *AddDatabaseRequest
	GetPort() *int32
	SetRegionId(v string) *AddDatabaseRequest
	GetRegionId() *string
}

type AddDatabaseRequest struct {
	// The client token that is used to ensure the idempotence of the request. The client generates the token. The token must be unique across different requests and is case-sensitive. The token can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// ETnLKlblzczshOTUbOCzxxxx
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
	// > Used only to verify whether the database connection is successful. No other operations are performed.
	//
	// example:
	//
	// 1234!2#%A***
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
	// dg-8d9bqu1030m****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The address used to access the database through the host where the gateway is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 127.0.XX.XX
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The port used to access the database through the host where the gateway is deployed.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
	// The region where the database resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s AddDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s AddDatabaseRequest) GoString() string {
	return s.String()
}

func (s *AddDatabaseRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddDatabaseRequest) GetDbDescription() *string {
	return s.DbDescription
}

func (s *AddDatabaseRequest) GetDbName() *string {
	return s.DbName
}

func (s *AddDatabaseRequest) GetDbPassword() *string {
	return s.DbPassword
}

func (s *AddDatabaseRequest) GetDbType() *string {
	return s.DbType
}

func (s *AddDatabaseRequest) GetDbUserName() *string {
	return s.DbUserName
}

func (s *AddDatabaseRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *AddDatabaseRequest) GetHost() *string {
	return s.Host
}

func (s *AddDatabaseRequest) GetPort() *int32 {
	return s.Port
}

func (s *AddDatabaseRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *AddDatabaseRequest) SetClientToken(v string) *AddDatabaseRequest {
	s.ClientToken = &v
	return s
}

func (s *AddDatabaseRequest) SetDbDescription(v string) *AddDatabaseRequest {
	s.DbDescription = &v
	return s
}

func (s *AddDatabaseRequest) SetDbName(v string) *AddDatabaseRequest {
	s.DbName = &v
	return s
}

func (s *AddDatabaseRequest) SetDbPassword(v string) *AddDatabaseRequest {
	s.DbPassword = &v
	return s
}

func (s *AddDatabaseRequest) SetDbType(v string) *AddDatabaseRequest {
	s.DbType = &v
	return s
}

func (s *AddDatabaseRequest) SetDbUserName(v string) *AddDatabaseRequest {
	s.DbUserName = &v
	return s
}

func (s *AddDatabaseRequest) SetGatewayId(v string) *AddDatabaseRequest {
	s.GatewayId = &v
	return s
}

func (s *AddDatabaseRequest) SetHost(v string) *AddDatabaseRequest {
	s.Host = &v
	return s
}

func (s *AddDatabaseRequest) SetPort(v int32) *AddDatabaseRequest {
	s.Port = &v
	return s
}

func (s *AddDatabaseRequest) SetRegionId(v string) *AddDatabaseRequest {
	s.RegionId = &v
	return s
}

func (s *AddDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
