// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestInstanceConnectionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccount(v string) *TestInstanceConnectionRequest
	GetAccount() *string
	SetDbType(v string) *TestInstanceConnectionRequest
	GetDbType() *string
	SetHost(v string) *TestInstanceConnectionRequest
	GetHost() *string
	SetId(v string) *TestInstanceConnectionRequest
	GetId() *string
	SetInstanceResourceId(v string) *TestInstanceConnectionRequest
	GetInstanceResourceId() *string
	SetInstanceSource(v string) *TestInstanceConnectionRequest
	GetInstanceSource() *string
	SetPassword(v string) *TestInstanceConnectionRequest
	GetPassword() *string
	SetPort(v string) *TestInstanceConnectionRequest
	GetPort() *string
	SetRegion(v string) *TestInstanceConnectionRequest
	GetRegion() *string
}

type TestInstanceConnectionRequest struct {
	// The name of the account.
	//
	// example:
	//
	// 1878076129455271
	Account *string `json:"Account,omitempty" xml:"Account,omitempty"`
	// The database type. For valid values, see [DbType parameter description](https://help.aliyun.com/document_detail/198106.html).
	//
	// example:
	//
	// polardb
	DbType *string `json:"DbType,omitempty" xml:"DbType,omitempty"`
	// The connection endpoint of the instance.
	//
	// example:
	//
	// xxx.mysql.rds.aliyuncs.com
	Host *string `json:"Host,omitempty" xml:"Host,omitempty"`
	// The ID of the instance.
	//
	// example:
	//
	// 24***
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the Alibaba Cloud database instance.
	//
	// example:
	//
	// rm-bp1p****
	InstanceResourceId *string `json:"InstanceResourceId,omitempty" xml:"InstanceResourceId,omitempty"`
	// The source of the instance.
	//
	// example:
	//
	// RDS
	InstanceSource *string `json:"InstanceSource,omitempty" xml:"InstanceSource,omitempty"`
	// The database password.
	//
	// example:
	//
	// ******
	Password *string `json:"Password,omitempty" xml:"Password,omitempty"`
	// The connection port of the database.
	//
	// example:
	//
	// 3306
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
	// The region ID of the instance.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"Region,omitempty" xml:"Region,omitempty"`
}

func (s TestInstanceConnectionRequest) String() string {
	return dara.Prettify(s)
}

func (s TestInstanceConnectionRequest) GoString() string {
	return s.String()
}

func (s *TestInstanceConnectionRequest) GetAccount() *string {
	return s.Account
}

func (s *TestInstanceConnectionRequest) GetDbType() *string {
	return s.DbType
}

func (s *TestInstanceConnectionRequest) GetHost() *string {
	return s.Host
}

func (s *TestInstanceConnectionRequest) GetId() *string {
	return s.Id
}

func (s *TestInstanceConnectionRequest) GetInstanceResourceId() *string {
	return s.InstanceResourceId
}

func (s *TestInstanceConnectionRequest) GetInstanceSource() *string {
	return s.InstanceSource
}

func (s *TestInstanceConnectionRequest) GetPassword() *string {
	return s.Password
}

func (s *TestInstanceConnectionRequest) GetPort() *string {
	return s.Port
}

func (s *TestInstanceConnectionRequest) GetRegion() *string {
	return s.Region
}

func (s *TestInstanceConnectionRequest) SetAccount(v string) *TestInstanceConnectionRequest {
	s.Account = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetDbType(v string) *TestInstanceConnectionRequest {
	s.DbType = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetHost(v string) *TestInstanceConnectionRequest {
	s.Host = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetId(v string) *TestInstanceConnectionRequest {
	s.Id = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetInstanceResourceId(v string) *TestInstanceConnectionRequest {
	s.InstanceResourceId = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetInstanceSource(v string) *TestInstanceConnectionRequest {
	s.InstanceSource = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetPassword(v string) *TestInstanceConnectionRequest {
	s.Password = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetPort(v string) *TestInstanceConnectionRequest {
	s.Port = &v
	return s
}

func (s *TestInstanceConnectionRequest) SetRegion(v string) *TestInstanceConnectionRequest {
	s.Region = &v
	return s
}

func (s *TestInstanceConnectionRequest) Validate() error {
	return dara.Validate(s)
}
