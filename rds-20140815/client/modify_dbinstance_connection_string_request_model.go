// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBInstanceConnectionStringRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBabelfishPort(v string) *ModifyDBInstanceConnectionStringRequest
	GetBabelfishPort() *string
	SetConnectionStringPrefix(v string) *ModifyDBInstanceConnectionStringRequest
	GetConnectionStringPrefix() *string
	SetCurrentConnectionString(v string) *ModifyDBInstanceConnectionStringRequest
	GetCurrentConnectionString() *string
	SetDBInstanceId(v string) *ModifyDBInstanceConnectionStringRequest
	GetDBInstanceId() *string
	SetGeneralGroupName(v string) *ModifyDBInstanceConnectionStringRequest
	GetGeneralGroupName() *string
	SetOwnerAccount(v string) *ModifyDBInstanceConnectionStringRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyDBInstanceConnectionStringRequest
	GetOwnerId() *int64
	SetPGBouncerPort(v string) *ModifyDBInstanceConnectionStringRequest
	GetPGBouncerPort() *string
	SetPort(v string) *ModifyDBInstanceConnectionStringRequest
	GetPort() *string
	SetResourceOwnerAccount(v string) *ModifyDBInstanceConnectionStringRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyDBInstanceConnectionStringRequest
	GetResourceOwnerId() *int64
	SetRetainVip(v bool) *ModifyDBInstanceConnectionStringRequest
	GetRetainVip() *bool
	SetTargetDBInstanceId(v string) *ModifyDBInstanceConnectionStringRequest
	GetTargetDBInstanceId() *string
}

type ModifyDBInstanceConnectionStringRequest struct {
	// The TDS port number for Babelfish for ApsaraDB RDS for PostgreSQL.
	//
	// > This parameter is only applicable to ApsaraDB RDS for PostgreSQL instances. For more information about Babelfish for ApsaraDB RDS for PostgreSQL, see [Babelfish overview](https://help.aliyun.com/document_detail/428613.html).
	//
	// example:
	//
	// 1433
	BabelfishPort *string `json:"BabelfishPort,omitempty" xml:"BabelfishPort,omitempty"`
	// The prefix of the new endpoint. You can only modify the prefix of the **CurrentConnectionString*	- parameter.
	//
	// > The prefix must be 8 to 64 characters in length and cannot contain Chinese characters or invalid characters (such as ~!#%^&*=+\|{}:\"",<>/?). We recommend that you use letters, digits, and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-****
	ConnectionStringPrefix *string `json:"ConnectionStringPrefix,omitempty" xml:"ConnectionStringPrefix,omitempty"`
	// The current endpoint of the instance. The endpoint can be an internal endpoint or public endpoint, or a classic network endpoint in hybrid access mode.
	//
	// > You cannot modify the read/write splitting endpoint.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-uf6wjk5x****.mysql.rds.aliyuncs.com
	CurrentConnectionString *string `json:"CurrentConnectionString,omitempty" xml:"CurrentConnectionString,omitempty"`
	// Instance ID of the instance. You can call the DescribeDBInstances operation to query instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rm-uf6wjk5****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The name of the group to which the general-purpose instance in the dedicated cluster belongs.
	//
	// example:
	//
	// rgc-bp1tkv8****
	GeneralGroupName *string `json:"GeneralGroupName,omitempty" xml:"GeneralGroupName,omitempty"`
	OwnerAccount     *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId          *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The PgBouncer port number.
	//
	// > This parameter is only applicable to ApsaraDB RDS for PostgreSQL instances. You can modify the PgBouncer port number only if PgBouncer is enabled.
	//
	// example:
	//
	// 6432
	PGBouncerPort *string `json:"PGBouncerPort,omitempty" xml:"PGBouncerPort,omitempty"`
	// The new port.
	//
	// This parameter is required.
	//
	// example:
	//
	// 3306
	Port                 *string `json:"Port,omitempty" xml:"Port,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// Specifies whether to retain the virtual IP address (VIP) when swapping endpoints.
	//
	// - **true**: Retains the VIP.
	//
	// - **false*	- (default): Does not retain the VIP.
	//
	// > This parameter is only supported for ApsaraDB RDS for PostgreSQL instances.
	//
	// example:
	//
	// false
	RetainVip *bool `json:"RetainVip,omitempty" xml:"RetainVip,omitempty"`
	// The instance ID of the destination ApsaraDB RDS for PostgreSQL instance with which you want to swap endpoints.
	//
	// > This parameter is only supported for ApsaraDB RDS for PostgreSQL instances.
	//
	// example:
	//
	// pgm-bp1206s14p3o****
	TargetDBInstanceId *string `json:"TargetDBInstanceId,omitempty" xml:"TargetDBInstanceId,omitempty"`
}

func (s ModifyDBInstanceConnectionStringRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBInstanceConnectionStringRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBInstanceConnectionStringRequest) GetBabelfishPort() *string {
	return s.BabelfishPort
}

func (s *ModifyDBInstanceConnectionStringRequest) GetConnectionStringPrefix() *string {
	return s.ConnectionStringPrefix
}

func (s *ModifyDBInstanceConnectionStringRequest) GetCurrentConnectionString() *string {
	return s.CurrentConnectionString
}

func (s *ModifyDBInstanceConnectionStringRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyDBInstanceConnectionStringRequest) GetGeneralGroupName() *string {
	return s.GeneralGroupName
}

func (s *ModifyDBInstanceConnectionStringRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyDBInstanceConnectionStringRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBInstanceConnectionStringRequest) GetPGBouncerPort() *string {
	return s.PGBouncerPort
}

func (s *ModifyDBInstanceConnectionStringRequest) GetPort() *string {
	return s.Port
}

func (s *ModifyDBInstanceConnectionStringRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyDBInstanceConnectionStringRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBInstanceConnectionStringRequest) GetRetainVip() *bool {
	return s.RetainVip
}

func (s *ModifyDBInstanceConnectionStringRequest) GetTargetDBInstanceId() *string {
	return s.TargetDBInstanceId
}

func (s *ModifyDBInstanceConnectionStringRequest) SetBabelfishPort(v string) *ModifyDBInstanceConnectionStringRequest {
	s.BabelfishPort = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetConnectionStringPrefix(v string) *ModifyDBInstanceConnectionStringRequest {
	s.ConnectionStringPrefix = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetCurrentConnectionString(v string) *ModifyDBInstanceConnectionStringRequest {
	s.CurrentConnectionString = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetDBInstanceId(v string) *ModifyDBInstanceConnectionStringRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetGeneralGroupName(v string) *ModifyDBInstanceConnectionStringRequest {
	s.GeneralGroupName = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetOwnerAccount(v string) *ModifyDBInstanceConnectionStringRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetOwnerId(v int64) *ModifyDBInstanceConnectionStringRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetPGBouncerPort(v string) *ModifyDBInstanceConnectionStringRequest {
	s.PGBouncerPort = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetPort(v string) *ModifyDBInstanceConnectionStringRequest {
	s.Port = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetResourceOwnerAccount(v string) *ModifyDBInstanceConnectionStringRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetResourceOwnerId(v int64) *ModifyDBInstanceConnectionStringRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetRetainVip(v bool) *ModifyDBInstanceConnectionStringRequest {
	s.RetainVip = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) SetTargetDBInstanceId(v string) *ModifyDBInstanceConnectionStringRequest {
	s.TargetDBInstanceId = &v
	return s
}

func (s *ModifyDBInstanceConnectionStringRequest) Validate() error {
	return dara.Validate(s)
}
