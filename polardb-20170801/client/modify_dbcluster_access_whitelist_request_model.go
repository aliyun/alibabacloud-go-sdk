// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBClusterAccessWhitelistRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDBClusterAccessWhitelistRequest
	GetClientToken() *string
	SetDBClusterIPArrayAttribute(v string) *ModifyDBClusterAccessWhitelistRequest
	GetDBClusterIPArrayAttribute() *string
	SetDBClusterIPArrayName(v string) *ModifyDBClusterAccessWhitelistRequest
	GetDBClusterIPArrayName() *string
	SetDBClusterId(v string) *ModifyDBClusterAccessWhitelistRequest
	GetDBClusterId() *string
	SetDryRun(v bool) *ModifyDBClusterAccessWhitelistRequest
	GetDryRun() *bool
	SetModifyMode(v string) *ModifyDBClusterAccessWhitelistRequest
	GetModifyMode() *string
	SetOwnerAccount(v string) *ModifyDBClusterAccessWhitelistRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyDBClusterAccessWhitelistRequest
	GetOwnerId() *int64
	SetPfsInstanceId(v string) *ModifyDBClusterAccessWhitelistRequest
	GetPfsInstanceId() *string
	SetProjectId(v string) *ModifyDBClusterAccessWhitelistRequest
	GetProjectId() *string
	SetResourceOwnerAccount(v string) *ModifyDBClusterAccessWhitelistRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyDBClusterAccessWhitelistRequest
	GetResourceOwnerId() *int64
	SetSecurityGroupIds(v string) *ModifyDBClusterAccessWhitelistRequest
	GetSecurityGroupIds() *string
	SetSecurityIps(v string) *ModifyDBClusterAccessWhitelistRequest
	GetSecurityIps() *string
	SetWhiteListType(v string) *ModifyDBClusterAccessWhitelistRequest
	GetWhiteListType() *string
}

type ModifyDBClusterAccessWhitelistRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the token, but you must make sure that the token is unique among different requests. The token can contain only ASCII characters and is case-sensitive. It can be up to 64 characters in length.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The attribute of the IP whitelist. If you set this parameter to **hidden**, the whitelist is not visible in the console.
	//
	// > - You cannot hide an IP whitelist that is already visible in the console.
	//
	// > - This parameter is supported only when **WhiteListType*	- is set to **IP**.
	//
	// example:
	//
	// hidden
	DBClusterIPArrayAttribute *string `json:"DBClusterIPArrayAttribute,omitempty" xml:"DBClusterIPArrayAttribute,omitempty"`
	// The name of the IP whitelist. The name must be 2 to 120 characters in length and can contain lowercase letters and digits. It must start with a letter and end with a letter or a digit.
	//
	// - If the specified whitelist name does not exist, the whitelist is created.
	//
	// - If the specified whitelist name already exists, the whitelist is modified.
	//
	// - If this parameter is not specified, the default whitelist is modified.
	//
	// > - A cluster supports a maximum of 50 IP whitelists.
	//
	// > - This parameter is supported only when **WhiteListType*	- is set to **IP**.
	//
	// example:
	//
	// default
	DBClusterIPArrayName *string `json:"DBClusterIPArrayName,omitempty" xml:"DBClusterIPArrayName,omitempty"`
	// The cluster ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-*************
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// Specifies whether to perform only a dry run. true: performs only a dry run and does not make actual changes. If the dry run succeeds, DryRunOperation is returned. If the dry run fails, the corresponding error code is returned. false: performs the actual operation. Default value: false.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// The modification mode of the IP whitelist. Valid values:
	//
	// - **Cover**: overwrites the original IP whitelist. This is the default value.
	//
	// - **Append**: appends IP addresses to the IP whitelist.
	//
	// - **Delete**: deletes IP addresses from the IP whitelist.
	//
	// > This parameter is supported only when **WhiteListType*	- is set to **IP**.
	//
	// example:
	//
	// Cover
	ModifyMode   *string `json:"ModifyMode,omitempty" xml:"ModifyMode,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The file system instance ID.
	//
	// example:
	//
	// pfs-xxx
	PfsInstanceId *string `json:"PfsInstanceId,omitempty" xml:"PfsInstanceId,omitempty"`
	// The unique identifier of the project.
	//
	// example:
	//
	// proj-xxxxxxxxxxxxxxxxxxxxxxxxxx
	ProjectId            *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The IDs of the security groups. Separate multiple security group IDs with commas (,).
	//
	// > - A cluster supports a maximum of three security groups.
	//
	// > - This parameter is supported only when **WhiteListType*	- is set to **SecurityGroup**.
	//
	// example:
	//
	// sg-*********
	SecurityGroupIds *string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty"`
	// The IP addresses or CIDR blocks in the IP whitelist. A maximum of 1,000 IP addresses or CIDR blocks can be added to all IP whitelists in total. Separate multiple IP addresses or CIDR blocks with commas (,). The following formats are supported:
	//
	// - IP address format, such as 10.23.12.24.
	//
	// - CIDR format, such as 10.23.12.24/24. 24 indicates the length of the prefix in the IP address. The prefix length ranges from 1 to 32.
	//
	// > This parameter is supported only when **WhiteListType*	- is set to **IP**.
	//
	// example:
	//
	// 10.23.12.24
	SecurityIps *string `json:"SecurityIps,omitempty" xml:"SecurityIps,omitempty"`
	// The type of the whitelist. Valid values:
	//
	// - **IP**: IP whitelist.
	//
	// - **SecurityGroup**: security group.
	//
	// - **ProjectIP**: ProjectIP whitelist.
	//
	// Default value: **IP**.
	//
	// example:
	//
	// IP
	WhiteListType *string `json:"WhiteListType,omitempty" xml:"WhiteListType,omitempty"`
}

func (s ModifyDBClusterAccessWhitelistRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBClusterAccessWhitelistRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetDBClusterIPArrayAttribute() *string {
	return s.DBClusterIPArrayAttribute
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetDBClusterIPArrayName() *string {
	return s.DBClusterIPArrayName
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetModifyMode() *string {
	return s.ModifyMode
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetPfsInstanceId() *string {
	return s.PfsInstanceId
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetSecurityGroupIds() *string {
	return s.SecurityGroupIds
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetSecurityIps() *string {
	return s.SecurityIps
}

func (s *ModifyDBClusterAccessWhitelistRequest) GetWhiteListType() *string {
	return s.WhiteListType
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetClientToken(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetDBClusterIPArrayAttribute(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.DBClusterIPArrayAttribute = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetDBClusterIPArrayName(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.DBClusterIPArrayName = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetDBClusterId(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetDryRun(v bool) *ModifyDBClusterAccessWhitelistRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetModifyMode(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.ModifyMode = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetOwnerAccount(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetOwnerId(v int64) *ModifyDBClusterAccessWhitelistRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetPfsInstanceId(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.PfsInstanceId = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetProjectId(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.ProjectId = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetResourceOwnerAccount(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetResourceOwnerId(v int64) *ModifyDBClusterAccessWhitelistRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetSecurityGroupIds(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.SecurityGroupIds = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetSecurityIps(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.SecurityIps = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) SetWhiteListType(v string) *ModifyDBClusterAccessWhitelistRequest {
	s.WhiteListType = &v
	return s
}

func (s *ModifyDBClusterAccessWhitelistRequest) Validate() error {
	return dara.Validate(s)
}
