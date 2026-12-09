// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyPGHbaConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyPGHbaConfigRequest
	GetClientToken() *string
	SetDBInstanceId(v string) *ModifyPGHbaConfigRequest
	GetDBInstanceId() *string
	SetHbaItem(v []*ModifyPGHbaConfigRequestHbaItem) *ModifyPGHbaConfigRequest
	GetHbaItem() []*ModifyPGHbaConfigRequestHbaItem
	SetOpsType(v string) *ModifyPGHbaConfigRequest
	GetOpsType() *string
	SetOwnerAccount(v string) *ModifyPGHbaConfigRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyPGHbaConfigRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *ModifyPGHbaConfigRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyPGHbaConfigRequest
	GetResourceOwnerId() *int64
}

type ModifyPGHbaConfigRequest struct {
	// The reserved parameter. No configuration is required.
	//
	// example:
	//
	// 1
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID. You can call the DescribeDBInstances operation to query the instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pgm-bp1lymyn1v3i****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The list of AD domain service information.
	//
	// This parameter is required.
	HbaItem []*ModifyPGHbaConfigRequestHbaItem `json:"HbaItem,omitempty" xml:"HbaItem,omitempty" type:"Repeated"`
	// The configuration type. You can use one of the following methods to modify the Active Directory (AD) domain service information.
	//
	// - **add**: Adds one or more records. The PriorityId parameter of the new records cannot be the same as that of existing records.
	//
	// - **delete**: Deletes one or more records. The records whose **PriorityId*	- parameter values match the specified values are deleted from the current configuration.
	//
	// - **modify**: Modifies one or more records. The records whose **PriorityId*	- parameter values match the specified values are modified in the current configuration.
	//
	// - **update**: Fully updates the configuration. The current configuration is overwritten by the passed configuration.
	//
	// This parameter is required.
	//
	// example:
	//
	// add
	OpsType              *string `json:"OpsType,omitempty" xml:"OpsType,omitempty"`
	OwnerAccount         *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ModifyPGHbaConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyPGHbaConfigRequest) GoString() string {
	return s.String()
}

func (s *ModifyPGHbaConfigRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyPGHbaConfigRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *ModifyPGHbaConfigRequest) GetHbaItem() []*ModifyPGHbaConfigRequestHbaItem {
	return s.HbaItem
}

func (s *ModifyPGHbaConfigRequest) GetOpsType() *string {
	return s.OpsType
}

func (s *ModifyPGHbaConfigRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyPGHbaConfigRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyPGHbaConfigRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyPGHbaConfigRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyPGHbaConfigRequest) SetClientToken(v string) *ModifyPGHbaConfigRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetDBInstanceId(v string) *ModifyPGHbaConfigRequest {
	s.DBInstanceId = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetHbaItem(v []*ModifyPGHbaConfigRequestHbaItem) *ModifyPGHbaConfigRequest {
	s.HbaItem = v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetOpsType(v string) *ModifyPGHbaConfigRequest {
	s.OpsType = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetOwnerAccount(v string) *ModifyPGHbaConfigRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetOwnerId(v int64) *ModifyPGHbaConfigRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetResourceOwnerAccount(v string) *ModifyPGHbaConfigRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) SetResourceOwnerId(v int64) *ModifyPGHbaConfigRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyPGHbaConfigRequest) Validate() error {
	if s.HbaItem != nil {
		for _, item := range s.HbaItem {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ModifyPGHbaConfigRequestHbaItem struct {
	// The IP address or CIDR block from which users are allowed to access the database. A value of 0.0.0.0/0 indicates that users are allowed to access the database from all IP addresses.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0.0.0.0/0
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// The name of the database that users are allowed to access. A value of all indicates that users are allowed to access all databases.
	//
	// If you specify multiple databases, separate them with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// all
	Database *string `json:"Database,omitempty" xml:"Database,omitempty"`
	// The subnet mask. If **Address*	- is an IP address, you can use this parameter to specify the subnet mask of the IP address.
	//
	// example:
	//
	// 0
	Mask *string `json:"Mask,omitempty" xml:"Mask,omitempty"`
	// The authentication method. Valid values:
	//
	// - **trust**
	//
	// - **reject**
	//
	// - **scram-sha-256**
	//
	// - **md5**
	//
	// - **password**
	//
	// - **gss**
	//
	// - **sspi**
	//
	// - **ldap**
	//
	// - **radius**
	//
	// - **cert**
	//
	// - **pam**
	//
	// This parameter is required.
	//
	// example:
	//
	// ldap
	Method *string `json:"Method,omitempty" xml:"Method,omitempty"`
	// The optional parameters for the authentication method. In this example, LDAP authentication is used and this parameter must be configured. For more information about the parameters, see [Authentication Methods](https://www.postgresql.org/docs/11/auth-methods.html).
	//
	// example:
	//
	// ldapserver=192.168.XX.XX ldapbasedn="CN=Users,DC=pgsqldomain,DC=net" ldapbinddn="CN=pgadminuser,CN=Users,DC=pgsqldomain,DC=net" ldapbindpasswd="Test123!" ldapsearchattribute="sAMAccountName"
	Option *string `json:"Option,omitempty" xml:"Option,omitempty"`
	// The priority of the record. Valid values: 0 to 10000. A value of 0 indicates the highest priority.
	//
	// This parameter is used to identify each record. When you add a record, the priority cannot be the same as that of an existing record. When you modify or delete a record, the priority must be the same as the PriorityId of the existing record to match the record.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	PriorityId *int32 `json:"PriorityId,omitempty" xml:"PriorityId,omitempty"`
	// The connection type. Valid values:
	//
	// - **host**: The record authenticates TCP/IP connections, including SSL and non-SSL connections.
	//
	// - **hostssl**: The record authenticates only TCP/IP connections established over SSL.
	//
	// - **hostnossl**: The record authenticates only TCP/IP connections established without SSL.
	//
	// > If you use the hostssl connection type, you must enable SSL encryption. For more information, see [SSL encryption](https://help.aliyun.com/document_detail/229518.html).
	//
	// This parameter is required.
	//
	// example:
	//
	// host
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The users who are allowed to access the database. Enter the usernames of the instance. If you specify multiple users, separate them with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// ldapuser
	User *string `json:"User,omitempty" xml:"User,omitempty"`
}

func (s ModifyPGHbaConfigRequestHbaItem) String() string {
	return dara.Prettify(s)
}

func (s ModifyPGHbaConfigRequestHbaItem) GoString() string {
	return s.String()
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetAddress() *string {
	return s.Address
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetDatabase() *string {
	return s.Database
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetMask() *string {
	return s.Mask
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetMethod() *string {
	return s.Method
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetOption() *string {
	return s.Option
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetPriorityId() *int32 {
	return s.PriorityId
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetType() *string {
	return s.Type
}

func (s *ModifyPGHbaConfigRequestHbaItem) GetUser() *string {
	return s.User
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetAddress(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.Address = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetDatabase(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.Database = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetMask(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.Mask = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetMethod(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.Method = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetOption(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.Option = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetPriorityId(v int32) *ModifyPGHbaConfigRequestHbaItem {
	s.PriorityId = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetType(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.Type = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) SetUser(v string) *ModifyPGHbaConfigRequestHbaItem {
	s.User = &v
	return s
}

func (s *ModifyPGHbaConfigRequestHbaItem) Validate() error {
	return dara.Validate(s)
}
