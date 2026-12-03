// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetInstanceFeatureGateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *GetInstanceFeatureGateResponseBody
	GetAccessDeniedDetail() *string
	SetData(v *GetInstanceFeatureGateResponseBodyData) *GetInstanceFeatureGateResponseBody
	GetData() *GetInstanceFeatureGateResponseBodyData
	SetErrCode(v string) *GetInstanceFeatureGateResponseBody
	GetErrCode() *string
	SetErrMessage(v string) *GetInstanceFeatureGateResponseBody
	GetErrMessage() *string
	SetHttpStatusCode(v int32) *GetInstanceFeatureGateResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *GetInstanceFeatureGateResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetInstanceFeatureGateResponseBody
	GetSuccess() *bool
	SetTotal(v int32) *GetInstanceFeatureGateResponseBody
	GetTotal() *int32
}

type GetInstanceFeatureGateResponseBody struct {
	// AccessDeniedDetail
	//
	// example:
	//
	// {     "PolicyType": "AccountLevelIdentityBasedPolicy",     "AuthPrincipalOwnerId": "xxx",     "EncodedDiagnosticMessage": "xxx",     "AuthPrincipalType": "xxx",     "AuthPrincipalDisplayName": "xxx",     "NoPermissionType": "ImplicitDeny",     "AuthAction": "sr:xxx"   }
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The returned data.
	Data *GetInstanceFeatureGateResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// InvalidParams
	ErrCode *string `json:"ErrCode,omitempty" xml:"ErrCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Invalid params: [instance not exists].
	ErrMessage *string `json:"ErrMessage,omitempty" xml:"ErrMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// B67D142D-D54E-184F-A306-22BDC01B2XXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// false
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of instances.
	//
	// example:
	//
	// 100
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s GetInstanceFeatureGateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceFeatureGateResponseBody) GoString() string {
	return s.String()
}

func (s *GetInstanceFeatureGateResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *GetInstanceFeatureGateResponseBody) GetData() *GetInstanceFeatureGateResponseBodyData {
	return s.Data
}

func (s *GetInstanceFeatureGateResponseBody) GetErrCode() *string {
	return s.ErrCode
}

func (s *GetInstanceFeatureGateResponseBody) GetErrMessage() *string {
	return s.ErrMessage
}

func (s *GetInstanceFeatureGateResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetInstanceFeatureGateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetInstanceFeatureGateResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetInstanceFeatureGateResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *GetInstanceFeatureGateResponseBody) SetAccessDeniedDetail(v string) *GetInstanceFeatureGateResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetData(v *GetInstanceFeatureGateResponseBodyData) *GetInstanceFeatureGateResponseBody {
	s.Data = v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetErrCode(v string) *GetInstanceFeatureGateResponseBody {
	s.ErrCode = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetErrMessage(v string) *GetInstanceFeatureGateResponseBody {
	s.ErrMessage = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetHttpStatusCode(v int32) *GetInstanceFeatureGateResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetRequestId(v string) *GetInstanceFeatureGateResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetSuccess(v bool) *GetInstanceFeatureGateResponseBody {
	s.Success = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) SetTotal(v int32) *GetInstanceFeatureGateResponseBody {
	s.Total = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetInstanceFeatureGateResponseBodyData struct {
	// Specifies whether controlling the restart process from the console is supported.
	//
	// example:
	//
	// true
	ConsoleControlRestart *bool `json:"ConsoleControlRestart,omitempty" xml:"ConsoleControlRestart,omitempty"`
	// Specifies whether managing materialized views is supported.
	//
	// example:
	//
	// true
	EnableManageMv *bool `json:"EnableManageMv,omitempty" xml:"EnableManageMv,omitempty"`
	// Specifies whether fully managed security groups are supported.
	//
	// example:
	//
	// true
	FullManagedSecurityGroup *bool `json:"FullManagedSecurityGroup,omitempty" xml:"FullManagedSecurityGroup,omitempty"`
	// Specifies whether mounting DLF meta tokens is supported.
	//
	// example:
	//
	// true
	MountDlfMetaToken *bool `json:"MountDlfMetaToken,omitempty" xml:"MountDlfMetaToken,omitempty"`
	// The list of added configuration types.
	SupportAddConfigTypes []*string `json:"SupportAddConfigTypes,omitempty" xml:"SupportAddConfigTypes,omitempty" type:"Repeated"`
	// Specifies whether data backup is supported. Valid values:
	//
	// - **1**: Data backup is supported.
	//
	// - **2**: Data backup is not supported.
	//
	// example:
	//
	// true
	SupportBackup *bool `json:"SupportBackup,omitempty" xml:"SupportBackup,omitempty"`
	// Specifies whether instances with free compute resources can be converted to pay-as-you-go instances. A value of true indicates that the conversion is supported. A value of false indicates that the conversion is not supported.
	SupportConvertComputeFreeToPostPaid *bool `json:"SupportConvertComputeFreeToPostPaid,omitempty" xml:"SupportConvertComputeFreeToPostPaid,omitempty"`
	// Specifies whether creating agents is supported.
	//
	// example:
	//
	// true
	SupportCreateAgent *bool `json:"SupportCreateAgent,omitempty" xml:"SupportCreateAgent,omitempty"`
	// Specifies whether creating compute groups of instance types other than standard is supported.
	//
	// example:
	//
	// true
	SupportCreateNonStandardNodeGroup *bool `json:"SupportCreateNonStandardNodeGroup,omitempty" xml:"SupportCreateNonStandardNodeGroup,omitempty"`
	// Specifies whether elastic ephemeral disks are supported.
	//
	// example:
	//
	// true
	SupportEed *bool `json:"SupportEed,omitempty" xml:"SupportEed,omitempty"`
	// Specifies whether AI functions are supported.
	//
	// example:
	//
	// true
	SupportEnableAi *bool `json:"SupportEnableAi,omitempty" xml:"SupportEnableAi,omitempty"`
	// Specifies whether enabling SSL is supported.
	//
	// example:
	//
	// true
	SupportEnableSSL *bool `json:"SupportEnableSSL,omitempty" xml:"SupportEnableSSL,omitempty"`
	// Specifies whether fast restart is supported during configuration changes.
	//
	// example:
	//
	// true
	SupportFastModeModifyConfig *bool `json:"SupportFastModeModifyConfig,omitempty" xml:"SupportFastModeModifyConfig,omitempty"`
	// Specifies whether modifying resources by using fast restart is supported.
	//
	// example:
	//
	// true
	SupportFastModeModifyResource *bool `json:"SupportFastModeModifyResource,omitempty" xml:"SupportFastModeModifyResource,omitempty"`
	// Specifies whether fast restart is supported.
	//
	// example:
	//
	// true
	SupportFastRestart *bool `json:"SupportFastRestart,omitempty" xml:"SupportFastRestart,omitempty"`
	// Specifies whether FE gateways are supported.
	//
	// example:
	//
	// true
	SupportFeGateway *bool `json:"SupportFeGateway,omitempty" xml:"SupportFeGateway,omitempty"`
	// Specifies whether custom domain names are supported.
	//
	// example:
	//
	// true
	SupportHostAlias *bool `json:"SupportHostAlias,omitempty" xml:"SupportHostAlias,omitempty"`
	// Specifies whether modifying the time zone is supported.
	//
	// example:
	//
	// true
	SupportModifyTimezone *bool `json:"SupportModifyTimezone,omitempty" xml:"SupportModifyTimezone,omitempty"`
	// Specifies whether deploying Observers across multiple zones is supported.
	//
	// example:
	//
	// true
	SupportMultiAZ *bool `json:"SupportMultiAZ,omitempty" xml:"SupportMultiAZ,omitempty"`
	// Specifies whether using compute nodes is supported.
	//
	// example:
	//
	// true
	UseComputeNode *bool `json:"UseComputeNode,omitempty" xml:"UseComputeNode,omitempty"`
	// The reason code for why KV compute groups cannot be created. This parameter is empty if KV compute groups are supported.
	//
	// example:
	//
	// UNSUPPORTED_VERSION
	KvComputeGroupUnavailableReason *string `json:"kvComputeGroupUnavailableReason,omitempty" xml:"kvComputeGroupUnavailableReason,omitempty"`
	// The list of reserved managed KV volume sets. This list is not returned in the current version.
	ManagedKvVolumeSets []*GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets `json:"managedKvVolumeSets,omitempty" xml:"managedKvVolumeSets,omitempty" type:"Repeated"`
	// The reason code for why multimodal compute groups cannot be created. This parameter is empty if multimodal compute groups are supported.
	//
	// example:
	//
	// UNSUPPORTED_VERSION
	MultimodalComputeGroupUnavailableReason *string `json:"multimodalComputeGroupUnavailableReason,omitempty" xml:"multimodalComputeGroupUnavailableReason,omitempty"`
	// Specifies whether Compaction Service is supported.
	SupportCompactionService *bool `json:"supportCompactionService,omitempty" xml:"supportCompactionService,omitempty"`
	// Specifies whether the Compaction Service whitelist feature is supported.
	//
	// example:
	//
	// true
	SupportCompactionServiceWhiteList *bool `json:"supportCompactionServiceWhiteList,omitempty" xml:"supportCompactionServiceWhiteList,omitempty"`
	// Specifies whether the current instance supports creating KV compute groups.
	//
	// example:
	//
	// false
	SupportKvComputeGroup *bool `json:"supportKvComputeGroup,omitempty" xml:"supportKvComputeGroup,omitempty"`
	// Specifies whether load-based auto scaling rules are supported.
	SupportLoadBasedAutoScaling *bool `json:"supportLoadBasedAutoScaling,omitempty" xml:"supportLoadBasedAutoScaling,omitempty"`
	// Specifies whether the current instance supports creating multimodal compute groups.
	//
	// example:
	//
	// false
	SupportMultimodalComputeGroup *bool `json:"supportMultimodalComputeGroup,omitempty" xml:"supportMultimodalComputeGroup,omitempty"`
	// Specifies whether the software version of the current instance supports configuring separate data disks and write-ahead log disks for KV compute groups.
	//
	// example:
	//
	// true
	SupportSplitKvDisks *bool `json:"supportSplitKvDisks,omitempty" xml:"supportSplitKvDisks,omitempty"`
	// The types of compute groups that can be created in the current DPI engine version.
	SupportedWarehouseTypes []*string `json:"supportedWarehouseTypes,omitempty" xml:"supportedWarehouseTypes,omitempty" type:"Repeated"`
}

func (s GetInstanceFeatureGateResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceFeatureGateResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetInstanceFeatureGateResponseBodyData) GetConsoleControlRestart() *bool {
	return s.ConsoleControlRestart
}

func (s *GetInstanceFeatureGateResponseBodyData) GetEnableManageMv() *bool {
	return s.EnableManageMv
}

func (s *GetInstanceFeatureGateResponseBodyData) GetFullManagedSecurityGroup() *bool {
	return s.FullManagedSecurityGroup
}

func (s *GetInstanceFeatureGateResponseBodyData) GetMountDlfMetaToken() *bool {
	return s.MountDlfMetaToken
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportAddConfigTypes() []*string {
	return s.SupportAddConfigTypes
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportBackup() *bool {
	return s.SupportBackup
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportConvertComputeFreeToPostPaid() *bool {
	return s.SupportConvertComputeFreeToPostPaid
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportCreateAgent() *bool {
	return s.SupportCreateAgent
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportCreateNonStandardNodeGroup() *bool {
	return s.SupportCreateNonStandardNodeGroup
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportEed() *bool {
	return s.SupportEed
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportEnableAi() *bool {
	return s.SupportEnableAi
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportEnableSSL() *bool {
	return s.SupportEnableSSL
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportFastModeModifyConfig() *bool {
	return s.SupportFastModeModifyConfig
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportFastModeModifyResource() *bool {
	return s.SupportFastModeModifyResource
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportFastRestart() *bool {
	return s.SupportFastRestart
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportFeGateway() *bool {
	return s.SupportFeGateway
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportHostAlias() *bool {
	return s.SupportHostAlias
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportModifyTimezone() *bool {
	return s.SupportModifyTimezone
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportMultiAZ() *bool {
	return s.SupportMultiAZ
}

func (s *GetInstanceFeatureGateResponseBodyData) GetUseComputeNode() *bool {
	return s.UseComputeNode
}

func (s *GetInstanceFeatureGateResponseBodyData) GetKvComputeGroupUnavailableReason() *string {
	return s.KvComputeGroupUnavailableReason
}

func (s *GetInstanceFeatureGateResponseBodyData) GetManagedKvVolumeSets() []*GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets {
	return s.ManagedKvVolumeSets
}

func (s *GetInstanceFeatureGateResponseBodyData) GetMultimodalComputeGroupUnavailableReason() *string {
	return s.MultimodalComputeGroupUnavailableReason
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportCompactionService() *bool {
	return s.SupportCompactionService
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportCompactionServiceWhiteList() *bool {
	return s.SupportCompactionServiceWhiteList
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportKvComputeGroup() *bool {
	return s.SupportKvComputeGroup
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportLoadBasedAutoScaling() *bool {
	return s.SupportLoadBasedAutoScaling
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportMultimodalComputeGroup() *bool {
	return s.SupportMultimodalComputeGroup
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportSplitKvDisks() *bool {
	return s.SupportSplitKvDisks
}

func (s *GetInstanceFeatureGateResponseBodyData) GetSupportedWarehouseTypes() []*string {
	return s.SupportedWarehouseTypes
}

func (s *GetInstanceFeatureGateResponseBodyData) SetConsoleControlRestart(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.ConsoleControlRestart = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetEnableManageMv(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.EnableManageMv = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetFullManagedSecurityGroup(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.FullManagedSecurityGroup = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetMountDlfMetaToken(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.MountDlfMetaToken = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportAddConfigTypes(v []*string) *GetInstanceFeatureGateResponseBodyData {
	s.SupportAddConfigTypes = v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportBackup(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportBackup = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportConvertComputeFreeToPostPaid(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportConvertComputeFreeToPostPaid = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportCreateAgent(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportCreateAgent = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportCreateNonStandardNodeGroup(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportCreateNonStandardNodeGroup = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportEed(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportEed = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportEnableAi(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportEnableAi = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportEnableSSL(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportEnableSSL = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportFastModeModifyConfig(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportFastModeModifyConfig = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportFastModeModifyResource(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportFastModeModifyResource = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportFastRestart(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportFastRestart = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportFeGateway(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportFeGateway = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportHostAlias(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportHostAlias = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportModifyTimezone(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportModifyTimezone = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportMultiAZ(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportMultiAZ = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetUseComputeNode(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.UseComputeNode = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetKvComputeGroupUnavailableReason(v string) *GetInstanceFeatureGateResponseBodyData {
	s.KvComputeGroupUnavailableReason = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetManagedKvVolumeSets(v []*GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) *GetInstanceFeatureGateResponseBodyData {
	s.ManagedKvVolumeSets = v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetMultimodalComputeGroupUnavailableReason(v string) *GetInstanceFeatureGateResponseBodyData {
	s.MultimodalComputeGroupUnavailableReason = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportCompactionService(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportCompactionService = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportCompactionServiceWhiteList(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportCompactionServiceWhiteList = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportKvComputeGroup(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportKvComputeGroup = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportLoadBasedAutoScaling(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportLoadBasedAutoScaling = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportMultimodalComputeGroup(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportMultimodalComputeGroup = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportSplitKvDisks(v bool) *GetInstanceFeatureGateResponseBodyData {
	s.SupportSplitKvDisks = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) SetSupportedWarehouseTypes(v []*string) *GetInstanceFeatureGateResponseBodyData {
	s.SupportedWarehouseTypes = v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyData) Validate() error {
	if s.ManagedKvVolumeSets != nil {
		for _, item := range s.ManagedKvVolumeSets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets struct {
	// The name of the data storage volume in the volume set.
	//
	// example:
	//
	// example_data_volume
	DataVolume *string `json:"dataVolume,omitempty" xml:"dataVolume,omitempty"`
	// The ID of the reserved volume set.
	//
	// example:
	//
	// example-volume-set
	SetId *string `json:"setId,omitempty" xml:"setId,omitempty"`
	// The name of the write-ahead log storage volume in the volume set.
	//
	// example:
	//
	// example_wal_volume
	WalVolume *string `json:"walVolume,omitempty" xml:"walVolume,omitempty"`
	// The name of the compute group associated with the volume set.
	//
	// example:
	//
	// analytics
	WarehouseName *string `json:"warehouseName,omitempty" xml:"warehouseName,omitempty"`
}

func (s GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) String() string {
	return dara.Prettify(s)
}

func (s GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) GoString() string {
	return s.String()
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) GetDataVolume() *string {
	return s.DataVolume
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) GetSetId() *string {
	return s.SetId
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) GetWalVolume() *string {
	return s.WalVolume
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) GetWarehouseName() *string {
	return s.WarehouseName
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) SetDataVolume(v string) *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets {
	s.DataVolume = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) SetSetId(v string) *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets {
	s.SetId = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) SetWalVolume(v string) *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets {
	s.WalVolume = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) SetWarehouseName(v string) *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets {
	s.WarehouseName = &v
	return s
}

func (s *GetInstanceFeatureGateResponseBodyDataManagedKvVolumeSets) Validate() error {
	return dara.Validate(s)
}
