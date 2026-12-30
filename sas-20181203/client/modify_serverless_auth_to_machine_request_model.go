// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyServerlessAuthToMachineRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppCriteria(v string) *ModifyServerlessAuthToMachineRequest
	GetAppCriteria() *string
	SetAuthItem(v string) *ModifyServerlessAuthToMachineRequest
	GetAuthItem() *string
	SetAutoBind(v int32) *ModifyServerlessAuthToMachineRequest
	GetAutoBind() *int32
	SetAutoOpenServerless(v bool) *ModifyServerlessAuthToMachineRequest
	GetAutoOpenServerless() *bool
	SetBindAll(v bool) *ModifyServerlessAuthToMachineRequest
	GetBindAll() *bool
	SetBindAppList(v []*string) *ModifyServerlessAuthToMachineRequest
	GetBindAppList() []*string
	SetBindAssetType(v string) *ModifyServerlessAuthToMachineRequest
	GetBindAssetType() *string
	SetBindTemplateIdList(v []*string) *ModifyServerlessAuthToMachineRequest
	GetBindTemplateIdList() []*string
	SetBindUuidList(v []*string) *ModifyServerlessAuthToMachineRequest
	GetBindUuidList() []*string
	SetClientToken(v string) *ModifyServerlessAuthToMachineRequest
	GetClientToken() *string
	SetCriteria(v string) *ModifyServerlessAuthToMachineRequest
	GetCriteria() *string
	SetDryRun(v bool) *ModifyServerlessAuthToMachineRequest
	GetDryRun() *bool
	SetLogicalExp(v string) *ModifyServerlessAuthToMachineRequest
	GetLogicalExp() *string
	SetNtmVersion(v string) *ModifyServerlessAuthToMachineRequest
	GetNtmVersion() *string
	SetPreBind(v int32) *ModifyServerlessAuthToMachineRequest
	GetPreBind() *int32
	SetPreBindOrderId(v int64) *ModifyServerlessAuthToMachineRequest
	GetPreBindOrderId() *int64
	SetResourceDirectoryUid(v int64) *ModifyServerlessAuthToMachineRequest
	GetResourceDirectoryUid() *int64
	SetUnBindAppList(v []*string) *ModifyServerlessAuthToMachineRequest
	GetUnBindAppList() []*string
	SetUnBindTemplateIdList(v []*string) *ModifyServerlessAuthToMachineRequest
	GetUnBindTemplateIdList() []*string
	SetUnBindUuidList(v []*string) *ModifyServerlessAuthToMachineRequest
	GetUnBindUuidList() []*string
}

type ModifyServerlessAuthToMachineRequest struct {
	// The query conditions for applications.
	//
	// example:
	//
	// **7ad7e3a
	AppCriteria *string `json:"AppCriteria,omitempty" xml:"AppCriteria,omitempty"`
	// The instance type. Valid values:
	//
	// - **SERVERLESS**: Serverless asset.
	//
	// example:
	//
	// SERVERLESS
	AuthItem *string `json:"AuthItem,omitempty" xml:"AuthItem,omitempty"`
	// Specifies whether to enable auto-binding. Valid values:
	//
	// - **0**: disabled.
	//
	// - **1**: enabled.
	//
	// example:
	//
	// 1
	AutoBind *int32 `json:"AutoBind,omitempty" xml:"AutoBind,omitempty"`
	// A value of true indicates that the pay-as-you-go and Serverless modules are automatically enabled before binding. This may incur fees and requires customer confirmation. In FUNCTION mode, enabling may be triggered even if there are no pods, as long as valid function bindings exist. Other modes require valid assets to be bound. Unbinding only does not trigger enabling. If this parameter is not specified or is set to false, the original behavior is maintained. This parameter cannot be used together with PreBind=1. If ServerlessOpening is returned, retry the binding later.
	AutoOpenServerless *bool `json:"AutoOpenServerless,omitempty" xml:"AutoOpenServerless,omitempty"`
	// Specifies whether to bind all assets. Default value: **false**. Valid values:
	//
	// - **true**: yes.
	//
	// - **false**: no.
	//
	// example:
	//
	// false
	BindAll *bool `json:"BindAll,omitempty" xml:"BindAll,omitempty"`
	// The list of application IDs to bind.
	//
	// > You can obtain the application IDs by calling the [ListMachineApps](~~ListMachineApps~~) operation.
	BindAppList []*string `json:"BindAppList,omitempty" xml:"BindAppList,omitempty" type:"Repeated"`
	// The asset type to operate. Valid values:
	//
	// - **INSTANCE**: instance.
	//
	// - **APP**: application.
	//
	// This parameter is required when you manage Serverless asset authorizations.
	//
	// example:
	//
	// APP
	BindAssetType *string `json:"BindAssetType,omitempty" xml:"BindAssetType,omitempty"`
	// Specifies the MicroSandbox template IDs for TEMPLATE mode or the Function Compute (FC) function IDs of the current account for FUNCTION mode. Each ID can be up to 64 characters in length. You can bind a function even if it has no running instances. Subsequent instances inherit the authorization based on the AutoBind rule.
	BindTemplateIdList []*string `json:"BindTemplateIdList,omitempty" xml:"BindTemplateIdList,omitempty" type:"Repeated"`
	// The list of asset UUIDs to bind.
	BindUuidList []*string `json:"BindUuidList,omitempty" xml:"BindUuidList,omitempty" type:"Repeated"`
	// The client token that is used to ensure the idempotence of the request. You must use different tokens for different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// example:
	//
	// 02fb3da4-130e-11e9-8e44-0016e04115b
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies the conditions for searching assets. This parameter is in JSON format. Pay attention to the case sensitivity when entering the parameter.
	//
	// > You can search for assets by using conditions such as the instance ID, instance name, VPC ID, region, and public IP address. You can call the [DescribeCriteria](~~DescribeCriteria~~) operation to query the supported search conditions.
	//
	// example:
	//
	// [{"name":"vulStatus","value":"YES","logicalExp":"AND"}]
	Criteria *string `json:"Criteria,omitempty" xml:"Criteria,omitempty"`
	// Specifies whether to only precheck the request. Valid values: true: only prechecks the request and does not perform the actual operation. false: performs the actual operation.
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
	// Specifies the logical relationship among multiple search conditions. Valid values:
	//
	// - **OR**: indicates the logical **OR*	- relationship among multiple conditions.
	//
	// - **AND**: indicates the logical **AND*	- relationship among multiple conditions.
	//
	// example:
	//
	// OR
	LogicalExp *string `json:"LogicalExp,omitempty" xml:"LogicalExp,omitempty"`
	// The NTM version code for pre-binding.
	//
	// example:
	//
	// level2
	NtmVersion *string `json:"NtmVersion,omitempty" xml:"NtmVersion,omitempty"`
	// Specifies whether to perform a pre-bind operation. Valid values:
	//
	// - **0**: no.
	//
	// - **1**: yes.
	//
	//
	// > After pre-binding is enabled, the system automatically binds the corresponding version of authorizations to the specified server after the purchase is completed.
	//
	// example:
	//
	// 1
	PreBind *int32 `json:"PreBind,omitempty" xml:"PreBind,omitempty"`
	// The ID of the pre-bind order.
	//
	// example:
	//
	// 233016**0482
	PreBindOrderId *int64 `json:"PreBindOrderId,omitempty" xml:"PreBindOrderId,omitempty"`
	// The UID of the associated resource directory.
	//
	// example:
	//
	// 123456
	ResourceDirectoryUid *int64 `json:"ResourceDirectoryUid,omitempty" xml:"ResourceDirectoryUid,omitempty"`
	// The list of application IDs to unbind.
	//
	// > You can obtain the application IDs by calling the [ListMachineApps](~~ListMachineApps~~) operation.
	UnBindAppList []*string `json:"UnBindAppList,omitempty" xml:"UnBindAppList,omitempty" type:"Repeated"`
	// Specifies the MicroSandbox template IDs to unbind and deactivate the corresponding continuous binding rules when BindAssetType is set to TEMPLATE. For FUNCTION mode, specifies the FC function IDs of the current customer. Each ID can be up to 64 characters in length. This unbinds the matched pods and stops subsequent authorization inheritance.
	UnBindTemplateIdList []*string `json:"UnBindTemplateIdList,omitempty" xml:"UnBindTemplateIdList,omitempty" type:"Repeated"`
	// The list of asset UUIDs to unbind.
	UnBindUuidList []*string `json:"UnBindUuidList,omitempty" xml:"UnBindUuidList,omitempty" type:"Repeated"`
}

func (s ModifyServerlessAuthToMachineRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyServerlessAuthToMachineRequest) GoString() string {
	return s.String()
}

func (s *ModifyServerlessAuthToMachineRequest) GetAppCriteria() *string {
	return s.AppCriteria
}

func (s *ModifyServerlessAuthToMachineRequest) GetAuthItem() *string {
	return s.AuthItem
}

func (s *ModifyServerlessAuthToMachineRequest) GetAutoBind() *int32 {
	return s.AutoBind
}

func (s *ModifyServerlessAuthToMachineRequest) GetAutoOpenServerless() *bool {
	return s.AutoOpenServerless
}

func (s *ModifyServerlessAuthToMachineRequest) GetBindAll() *bool {
	return s.BindAll
}

func (s *ModifyServerlessAuthToMachineRequest) GetBindAppList() []*string {
	return s.BindAppList
}

func (s *ModifyServerlessAuthToMachineRequest) GetBindAssetType() *string {
	return s.BindAssetType
}

func (s *ModifyServerlessAuthToMachineRequest) GetBindTemplateIdList() []*string {
	return s.BindTemplateIdList
}

func (s *ModifyServerlessAuthToMachineRequest) GetBindUuidList() []*string {
	return s.BindUuidList
}

func (s *ModifyServerlessAuthToMachineRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyServerlessAuthToMachineRequest) GetCriteria() *string {
	return s.Criteria
}

func (s *ModifyServerlessAuthToMachineRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ModifyServerlessAuthToMachineRequest) GetLogicalExp() *string {
	return s.LogicalExp
}

func (s *ModifyServerlessAuthToMachineRequest) GetNtmVersion() *string {
	return s.NtmVersion
}

func (s *ModifyServerlessAuthToMachineRequest) GetPreBind() *int32 {
	return s.PreBind
}

func (s *ModifyServerlessAuthToMachineRequest) GetPreBindOrderId() *int64 {
	return s.PreBindOrderId
}

func (s *ModifyServerlessAuthToMachineRequest) GetResourceDirectoryUid() *int64 {
	return s.ResourceDirectoryUid
}

func (s *ModifyServerlessAuthToMachineRequest) GetUnBindAppList() []*string {
	return s.UnBindAppList
}

func (s *ModifyServerlessAuthToMachineRequest) GetUnBindTemplateIdList() []*string {
	return s.UnBindTemplateIdList
}

func (s *ModifyServerlessAuthToMachineRequest) GetUnBindUuidList() []*string {
	return s.UnBindUuidList
}

func (s *ModifyServerlessAuthToMachineRequest) SetAppCriteria(v string) *ModifyServerlessAuthToMachineRequest {
	s.AppCriteria = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetAuthItem(v string) *ModifyServerlessAuthToMachineRequest {
	s.AuthItem = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetAutoBind(v int32) *ModifyServerlessAuthToMachineRequest {
	s.AutoBind = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetAutoOpenServerless(v bool) *ModifyServerlessAuthToMachineRequest {
	s.AutoOpenServerless = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetBindAll(v bool) *ModifyServerlessAuthToMachineRequest {
	s.BindAll = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetBindAppList(v []*string) *ModifyServerlessAuthToMachineRequest {
	s.BindAppList = v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetBindAssetType(v string) *ModifyServerlessAuthToMachineRequest {
	s.BindAssetType = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetBindTemplateIdList(v []*string) *ModifyServerlessAuthToMachineRequest {
	s.BindTemplateIdList = v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetBindUuidList(v []*string) *ModifyServerlessAuthToMachineRequest {
	s.BindUuidList = v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetClientToken(v string) *ModifyServerlessAuthToMachineRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetCriteria(v string) *ModifyServerlessAuthToMachineRequest {
	s.Criteria = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetDryRun(v bool) *ModifyServerlessAuthToMachineRequest {
	s.DryRun = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetLogicalExp(v string) *ModifyServerlessAuthToMachineRequest {
	s.LogicalExp = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetNtmVersion(v string) *ModifyServerlessAuthToMachineRequest {
	s.NtmVersion = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetPreBind(v int32) *ModifyServerlessAuthToMachineRequest {
	s.PreBind = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetPreBindOrderId(v int64) *ModifyServerlessAuthToMachineRequest {
	s.PreBindOrderId = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetResourceDirectoryUid(v int64) *ModifyServerlessAuthToMachineRequest {
	s.ResourceDirectoryUid = &v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetUnBindAppList(v []*string) *ModifyServerlessAuthToMachineRequest {
	s.UnBindAppList = v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetUnBindTemplateIdList(v []*string) *ModifyServerlessAuthToMachineRequest {
	s.UnBindTemplateIdList = v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) SetUnBindUuidList(v []*string) *ModifyServerlessAuthToMachineRequest {
	s.UnBindUuidList = v
	return s
}

func (s *ModifyServerlessAuthToMachineRequest) Validate() error {
	return dara.Validate(s)
}
