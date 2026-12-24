// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDatabaseRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDbDescription(v string) *ModifyDatabaseRequest
	GetDbDescription() *string
	SetDbName(v string) *ModifyDatabaseRequest
	GetDbName() *string
	SetDbPassword(v string) *ModifyDatabaseRequest
	GetDbPassword() *string
	SetDbType(v string) *ModifyDatabaseRequest
	GetDbType() *string
	SetDbUserName(v string) *ModifyDatabaseRequest
	GetDbUserName() *string
	SetHost(v string) *ModifyDatabaseRequest
	GetHost() *string
	SetInstanceId(v string) *ModifyDatabaseRequest
	GetInstanceId() *string
	SetPort(v int32) *ModifyDatabaseRequest
	GetPort() *int32
}

type ModifyDatabaseRequest struct {
	// The database description.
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
	// 817130****
	DbPassword *string `json:"DbPassword,omitempty" xml:"DbPassword,omitempty"`
	// The database type.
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
	// The address used to access the database through the host where the gateway resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// 127.0.XX.XX
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The database instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// dg-db-n2a285spnpy3****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The port used to access the database through the host where the gateway resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3306
	Port *int32 `json:"Port,omitempty" xml:"Port,omitempty"`
}

func (s ModifyDatabaseRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDatabaseRequest) GoString() string {
	return s.String()
}

func (s *ModifyDatabaseRequest) GetDbDescription() *string {
	return s.DbDescription
}

func (s *ModifyDatabaseRequest) GetDbName() *string {
	return s.DbName
}

func (s *ModifyDatabaseRequest) GetDbPassword() *string {
	return s.DbPassword
}

func (s *ModifyDatabaseRequest) GetDbType() *string {
	return s.DbType
}

func (s *ModifyDatabaseRequest) GetDbUserName() *string {
	return s.DbUserName
}

func (s *ModifyDatabaseRequest) GetHost() *string {
	return s.Host
}

func (s *ModifyDatabaseRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ModifyDatabaseRequest) GetPort() *int32 {
	return s.Port
}

func (s *ModifyDatabaseRequest) SetDbDescription(v string) *ModifyDatabaseRequest {
	s.DbDescription = &v
	return s
}

func (s *ModifyDatabaseRequest) SetDbName(v string) *ModifyDatabaseRequest {
	s.DbName = &v
	return s
}

func (s *ModifyDatabaseRequest) SetDbPassword(v string) *ModifyDatabaseRequest {
	s.DbPassword = &v
	return s
}

func (s *ModifyDatabaseRequest) SetDbType(v string) *ModifyDatabaseRequest {
	s.DbType = &v
	return s
}

func (s *ModifyDatabaseRequest) SetDbUserName(v string) *ModifyDatabaseRequest {
	s.DbUserName = &v
	return s
}

func (s *ModifyDatabaseRequest) SetHost(v string) *ModifyDatabaseRequest {
	s.Host = &v
	return s
}

func (s *ModifyDatabaseRequest) SetInstanceId(v string) *ModifyDatabaseRequest {
	s.InstanceId = &v
	return s
}

func (s *ModifyDatabaseRequest) SetPort(v int32) *ModifyDatabaseRequest {
	s.Port = &v
	return s
}

func (s *ModifyDatabaseRequest) Validate() error {
	return dara.Validate(s)
}
