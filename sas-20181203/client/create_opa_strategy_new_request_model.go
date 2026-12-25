// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOpaStrategyNewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlarmDetail(v *CreateOpaStrategyNewRequestAlarmDetail) *CreateOpaStrategyNewRequest
	GetAlarmDetail() *CreateOpaStrategyNewRequestAlarmDetail
	SetClusterId(v string) *CreateOpaStrategyNewRequest
	GetClusterId() *string
	SetClusterName(v string) *CreateOpaStrategyNewRequest
	GetClusterName() *string
	SetDescription(v string) *CreateOpaStrategyNewRequest
	GetDescription() *string
	SetImageName(v []*string) *CreateOpaStrategyNewRequest
	GetImageName() []*string
	SetLabel(v []*string) *CreateOpaStrategyNewRequest
	GetLabel() []*string
	SetMaliciousImage(v bool) *CreateOpaStrategyNewRequest
	GetMaliciousImage() *bool
	SetRegistryScope(v *CreateOpaStrategyNewRequestRegistryScope) *CreateOpaStrategyNewRequest
	GetRegistryScope() *CreateOpaStrategyNewRequestRegistryScope
	SetResourceDirectoryAccountId(v int64) *CreateOpaStrategyNewRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v int32) *CreateOpaStrategyNewRequest
	GetRuleAction() *int32
	SetScopes(v []*CreateOpaStrategyNewRequestScopes) *CreateOpaStrategyNewRequest
	GetScopes() []*CreateOpaStrategyNewRequestScopes
	SetStrategyId(v int64) *CreateOpaStrategyNewRequest
	GetStrategyId() *int64
	SetStrategyName(v string) *CreateOpaStrategyNewRequest
	GetStrategyName() *string
	SetStrategyTemplateId(v int64) *CreateOpaStrategyNewRequest
	GetStrategyTemplateId() *int64
	SetUnScanedImage(v bool) *CreateOpaStrategyNewRequest
	GetUnScanedImage() *bool
	SetWhiteList(v []*string) *CreateOpaStrategyNewRequest
	GetWhiteList() []*string
}

type CreateOpaStrategyNewRequest struct {
	// The details of the alert content included in the policy.
	AlarmDetail *CreateOpaStrategyNewRequestAlarmDetail `json:"AlarmDetail,omitempty" xml:"AlarmDetail,omitempty" type:"Struct"`
	// Deprecated
	//
	// The cluster ID.
	//
	// 	Notice: Deprecated.</notice>
	//
	// example:
	//
	// cfa7e2fb8c221483ba59e098c34c6****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// Deprecated
	//
	// The cluster name.
	//
	// 	Notice: Deprecated.</notice>
	//
	// example:
	//
	// sas-test-cnnf
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The policy description.
	//
	// example:
	//
	// default policy
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of image names.
	ImageName []*string `json:"ImageName,omitempty" xml:"ImageName,omitempty" type:"Repeated"`
	// The list of container labels.
	Label []*string `json:"Label,omitempty" xml:"Label,omitempty" type:"Repeated"`
	// Specifies whether the policy supports malicious images from the Internet. Valid values:
	//
	// - **true**: Supported.
	//
	// - **false**: Not supported.
	//
	// example:
	//
	// true
	MaliciousImage *bool `json:"MaliciousImage,omitempty" xml:"MaliciousImage,omitempty"`
	// The list of sources included in the check. If left empty, all sources are included. Limits the ACR image sources to which the rule applies. If omitted, no filtering by source is performed.
	RegistryScope *CreateOpaStrategyNewRequestRegistryScope `json:"RegistryScope,omitempty" xml:"RegistryScope,omitempty" type:"Struct"`
	// The ID of the member accounts (Alibaba Cloud accounts) in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The action to perform when the policy is matched. Valid values:
	//
	// - **1**: alert
	//
	// - **2**: block
	//
	// - **3**: allow
	//
	// example:
	//
	// 1
	RuleAction *int32 `json:"RuleAction,omitempty" xml:"RuleAction,omitempty"`
	// The list of policy scopes.
	Scopes []*CreateOpaStrategyNewRequestScopes `json:"Scopes,omitempty" xml:"Scopes,omitempty" type:"Repeated"`
	// The policy ID.
	//
	// > You can call the [ListOpaClusterStrategyNew](https://help.aliyun.com/document_detail/2623574.html) operation to obtain this parameter.
	//
	// 	Notice: This parameter is invalid when you create a policy.</notice>
	//
	// example:
	//
	// 16
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
	// The policy name.
	//
	// example:
	//
	// default
	StrategyName *string `json:"StrategyName,omitempty" xml:"StrategyName,omitempty"`
	// The policy template ID.
	//
	// > You can call the [GetOpaStrategyTemplateSummary](https://help.aliyun.com/document_detail/2539952.html) operation to obtain this parameter.
	//
	// example:
	//
	// 109
	StrategyTemplateId *int64 `json:"StrategyTemplateId,omitempty" xml:"StrategyTemplateId,omitempty"`
	// Specifies whether the policy supports unscanned images. Valid values:
	//
	// - **true**: Supported.
	//
	// - **false**: Not supported.
	//
	// example:
	//
	// true
	UnScanedImage *bool `json:"UnScanedImage,omitempty" xml:"UnScanedImage,omitempty"`
	// The whitelist.
	WhiteList []*string `json:"WhiteList,omitempty" xml:"WhiteList,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequest) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequest) GetAlarmDetail() *CreateOpaStrategyNewRequestAlarmDetail {
	return s.AlarmDetail
}

func (s *CreateOpaStrategyNewRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateOpaStrategyNewRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *CreateOpaStrategyNewRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateOpaStrategyNewRequest) GetImageName() []*string {
	return s.ImageName
}

func (s *CreateOpaStrategyNewRequest) GetLabel() []*string {
	return s.Label
}

func (s *CreateOpaStrategyNewRequest) GetMaliciousImage() *bool {
	return s.MaliciousImage
}

func (s *CreateOpaStrategyNewRequest) GetRegistryScope() *CreateOpaStrategyNewRequestRegistryScope {
	return s.RegistryScope
}

func (s *CreateOpaStrategyNewRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateOpaStrategyNewRequest) GetRuleAction() *int32 {
	return s.RuleAction
}

func (s *CreateOpaStrategyNewRequest) GetScopes() []*CreateOpaStrategyNewRequestScopes {
	return s.Scopes
}

func (s *CreateOpaStrategyNewRequest) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *CreateOpaStrategyNewRequest) GetStrategyName() *string {
	return s.StrategyName
}

func (s *CreateOpaStrategyNewRequest) GetStrategyTemplateId() *int64 {
	return s.StrategyTemplateId
}

func (s *CreateOpaStrategyNewRequest) GetUnScanedImage() *bool {
	return s.UnScanedImage
}

func (s *CreateOpaStrategyNewRequest) GetWhiteList() []*string {
	return s.WhiteList
}

func (s *CreateOpaStrategyNewRequest) SetAlarmDetail(v *CreateOpaStrategyNewRequestAlarmDetail) *CreateOpaStrategyNewRequest {
	s.AlarmDetail = v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetClusterId(v string) *CreateOpaStrategyNewRequest {
	s.ClusterId = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetClusterName(v string) *CreateOpaStrategyNewRequest {
	s.ClusterName = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetDescription(v string) *CreateOpaStrategyNewRequest {
	s.Description = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetImageName(v []*string) *CreateOpaStrategyNewRequest {
	s.ImageName = v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetLabel(v []*string) *CreateOpaStrategyNewRequest {
	s.Label = v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetMaliciousImage(v bool) *CreateOpaStrategyNewRequest {
	s.MaliciousImage = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetRegistryScope(v *CreateOpaStrategyNewRequestRegistryScope) *CreateOpaStrategyNewRequest {
	s.RegistryScope = v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetResourceDirectoryAccountId(v int64) *CreateOpaStrategyNewRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetRuleAction(v int32) *CreateOpaStrategyNewRequest {
	s.RuleAction = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetScopes(v []*CreateOpaStrategyNewRequestScopes) *CreateOpaStrategyNewRequest {
	s.Scopes = v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetStrategyId(v int64) *CreateOpaStrategyNewRequest {
	s.StrategyId = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetStrategyName(v string) *CreateOpaStrategyNewRequest {
	s.StrategyName = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetStrategyTemplateId(v int64) *CreateOpaStrategyNewRequest {
	s.StrategyTemplateId = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetUnScanedImage(v bool) *CreateOpaStrategyNewRequest {
	s.UnScanedImage = &v
	return s
}

func (s *CreateOpaStrategyNewRequest) SetWhiteList(v []*string) *CreateOpaStrategyNewRequest {
	s.WhiteList = v
	return s
}

func (s *CreateOpaStrategyNewRequest) Validate() error {
	if s.AlarmDetail != nil {
		if err := s.AlarmDetail.Validate(); err != nil {
			return err
		}
	}
	if s.RegistryScope != nil {
		if err := s.RegistryScope.Validate(); err != nil {
			return err
		}
	}
	if s.Scopes != nil {
		for _, item := range s.Scopes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetail struct {
	// The baseline.
	Baseline *CreateOpaStrategyNewRequestAlarmDetailBaseline `json:"Baseline,omitempty" xml:"Baseline,omitempty" type:"Struct"`
	// The information about risky image build commands.
	BuildRisk *CreateOpaStrategyNewRequestAlarmDetailBuildRisk `json:"BuildRisk,omitempty" xml:"BuildRisk,omitempty" type:"Struct"`
	// The malicious sample information.
	MaliciousFile *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile `json:"MaliciousFile,omitempty" xml:"MaliciousFile,omitempty" type:"Struct"`
	// The sensitive file information.
	SensitiveFile *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile `json:"SensitiveFile,omitempty" xml:"SensitiveFile,omitempty" type:"Struct"`
	// The vulnerability item information.
	Vul *CreateOpaStrategyNewRequestAlarmDetailVul `json:"Vul,omitempty" xml:"Vul,omitempty" type:"Struct"`
}

func (s CreateOpaStrategyNewRequestAlarmDetail) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetail) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) GetBaseline() *CreateOpaStrategyNewRequestAlarmDetailBaseline {
	return s.Baseline
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) GetBuildRisk() *CreateOpaStrategyNewRequestAlarmDetailBuildRisk {
	return s.BuildRisk
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) GetMaliciousFile() *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile {
	return s.MaliciousFile
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) GetSensitiveFile() *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile {
	return s.SensitiveFile
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) GetVul() *CreateOpaStrategyNewRequestAlarmDetailVul {
	return s.Vul
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) SetBaseline(v *CreateOpaStrategyNewRequestAlarmDetailBaseline) *CreateOpaStrategyNewRequestAlarmDetail {
	s.Baseline = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) SetBuildRisk(v *CreateOpaStrategyNewRequestAlarmDetailBuildRisk) *CreateOpaStrategyNewRequestAlarmDetail {
	s.BuildRisk = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) SetMaliciousFile(v *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) *CreateOpaStrategyNewRequestAlarmDetail {
	s.MaliciousFile = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) SetSensitiveFile(v *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) *CreateOpaStrategyNewRequestAlarmDetail {
	s.SensitiveFile = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) SetVul(v *CreateOpaStrategyNewRequestAlarmDetailVul) *CreateOpaStrategyNewRequestAlarmDetail {
	s.Vul = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetail) Validate() error {
	if s.Baseline != nil {
		if err := s.Baseline.Validate(); err != nil {
			return err
		}
	}
	if s.BuildRisk != nil {
		if err := s.BuildRisk.Validate(); err != nil {
			return err
		}
	}
	if s.MaliciousFile != nil {
		if err := s.MaliciousFile.Validate(); err != nil {
			return err
		}
	}
	if s.SensitiveFile != nil {
		if err := s.SensitiveFile.Validate(); err != nil {
			return err
		}
	}
	if s.Vul != nil {
		if err := s.Vul.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetailBaseline struct {
	// The list of baseline check items.
	Item []*CreateOpaStrategyNewRequestAlarmDetailBaselineItem `json:"Item,omitempty" xml:"Item,omitempty" type:"Repeated"`
	// The risk level.
	RiskLevel []*string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailBaseline) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailBaseline) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaseline) GetItem() []*CreateOpaStrategyNewRequestAlarmDetailBaselineItem {
	return s.Item
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaseline) GetRiskLevel() []*string {
	return s.RiskLevel
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaseline) SetItem(v []*CreateOpaStrategyNewRequestAlarmDetailBaselineItem) *CreateOpaStrategyNewRequestAlarmDetailBaseline {
	s.Item = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaseline) SetRiskLevel(v []*string) *CreateOpaStrategyNewRequestAlarmDetailBaseline {
	s.RiskLevel = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaseline) Validate() error {
	if s.Item != nil {
		for _, item := range s.Item {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetailBaselineItem struct {
	// The ID of the baseline check item.
	//
	// > You can call the [GetOpaClusterBaseLineList](https://help.aliyun.com/document_detail/2539883.html) operation to query this value (ItemKey).
	//
	// example:
	//
	// hc.image.checklist.identify.hc_exploit_couchdb_linux.item
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the baseline check item.
	//
	// > You can call the [GetOpaClusterBaseLineList](https://help.aliyun.com/document_detail/2539883.html) operation to query this value (Alias).
	//
	// example:
	//
	// Unauthorized access to CouchDB configuration risk
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailBaselineItem) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailBaselineItem) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaselineItem) GetId() *string {
	return s.Id
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaselineItem) GetName() *string {
	return s.Name
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaselineItem) SetId(v string) *CreateOpaStrategyNewRequestAlarmDetailBaselineItem {
	s.Id = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaselineItem) SetName(v string) *CreateOpaStrategyNewRequestAlarmDetailBaselineItem {
	s.Name = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBaselineItem) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestAlarmDetailBuildRisk struct {
	// The list of risk items.
	Item []*CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem `json:"Item,omitempty" xml:"Item,omitempty" type:"Repeated"`
	// The list of risk levels.
	RiskLevel []*string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailBuildRisk) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailBuildRisk) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRisk) GetItem() []*CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem {
	return s.Item
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRisk) GetRiskLevel() []*string {
	return s.RiskLevel
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRisk) SetItem(v []*CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) *CreateOpaStrategyNewRequestAlarmDetailBuildRisk {
	s.Item = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRisk) SetRiskLevel(v []*string) *CreateOpaStrategyNewRequestAlarmDetailBuildRisk {
	s.RiskLevel = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRisk) Validate() error {
	if s.Item != nil {
		for _, item := range s.Item {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem struct {
	// The ID of the risky image build command type.
	//
	// > You can call the [ListImageBuildRiskItem](~~ListImageBuildRiskItem~~) operation to query this value.
	//
	// example:
	//
	// key
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the risky image build command type.
	//
	// > You can call the [ListImageBuildRiskItem](~~ListImageBuildRiskItem~~) operation to query this value.
	//
	// example:
	//
	// name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) GetId() *string {
	return s.Id
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) GetName() *string {
	return s.Name
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) SetId(v string) *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem {
	s.Id = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) SetName(v string) *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem {
	s.Name = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailBuildRiskItem) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestAlarmDetailMaliciousFile struct {
	// The list of malicious samples.
	Item []*CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem `json:"Item,omitempty" xml:"Item,omitempty" type:"Repeated"`
	// The list of risk levels.
	RiskLevel []*string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) GetItem() []*CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem {
	return s.Item
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) GetRiskLevel() []*string {
	return s.RiskLevel
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) SetItem(v []*CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile {
	s.Item = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) SetRiskLevel(v []*string) *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile {
	s.RiskLevel = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFile) Validate() error {
	if s.Item != nil {
		for _, item := range s.Item {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem struct {
	// The ID of the malicious sample.
	//
	// > You can call the [DescribeMatchedMaliciousNames](~~DescribeMatchedMaliciousNames~~) operation to query this value.
	//
	// example:
	//
	// 3685699
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the malicious sample.
	//
	// > You can call the [DescribeMatchedMaliciousNames](~~DescribeMatchedMaliciousNames~~) operation to query this value.
	//
	// example:
	//
	// abnormal binary file
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) GetId() *string {
	return s.Id
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) GetName() *string {
	return s.Name
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) SetId(v string) *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem {
	s.Id = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) SetName(v string) *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem {
	s.Name = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailMaliciousFileItem) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestAlarmDetailSensitiveFile struct {
	// The list of sensitive file check items.
	Item []*CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem `json:"Item,omitempty" xml:"Item,omitempty" type:"Repeated"`
	// The list of risk levels.
	RiskLevel []*string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) GetItem() []*CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem {
	return s.Item
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) GetRiskLevel() []*string {
	return s.RiskLevel
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) SetItem(v []*CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile {
	s.Item = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) SetRiskLevel(v []*string) *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile {
	s.RiskLevel = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFile) Validate() error {
	if s.Item != nil {
		for _, item := range s.Item {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem struct {
	// The ID of the sensitive file type.
	//
	// > You can call the [GetSensitiveDefineRuleConfig](~~GetSensitiveDefineRuleConfig~~) operation to query this value.
	//
	// example:
	//
	// key
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the sensitive file type.
	//
	// > You can call the [GetSensitiveDefineRuleConfig](~~GetSensitiveDefineRuleConfig~~) operation to query this value.
	//
	// example:
	//
	// name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) GetId() *string {
	return s.Id
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) GetName() *string {
	return s.Name
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) SetId(v string) *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem {
	s.Id = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) SetName(v string) *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem {
	s.Name = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailSensitiveFileItem) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestAlarmDetailVul struct {
	// The list of vulnerabilities.
	Item []*CreateOpaStrategyNewRequestAlarmDetailVulItem `json:"Item,omitempty" xml:"Item,omitempty" type:"Repeated"`
	// The list of vulnerability types.
	RiskClass []*CreateOpaStrategyNewRequestAlarmDetailVulRiskClass `json:"RiskClass,omitempty" xml:"RiskClass,omitempty" type:"Repeated"`
	// The list of risk levels.
	RiskLevel []*string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailVul) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailVul) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) GetItem() []*CreateOpaStrategyNewRequestAlarmDetailVulItem {
	return s.Item
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) GetRiskClass() []*CreateOpaStrategyNewRequestAlarmDetailVulRiskClass {
	return s.RiskClass
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) GetRiskLevel() []*string {
	return s.RiskLevel
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) SetItem(v []*CreateOpaStrategyNewRequestAlarmDetailVulItem) *CreateOpaStrategyNewRequestAlarmDetailVul {
	s.Item = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) SetRiskClass(v []*CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) *CreateOpaStrategyNewRequestAlarmDetailVul {
	s.RiskClass = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) SetRiskLevel(v []*string) *CreateOpaStrategyNewRequestAlarmDetailVul {
	s.RiskLevel = v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVul) Validate() error {
	if s.Item != nil {
		for _, item := range s.Item {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.RiskClass != nil {
		for _, item := range s.RiskClass {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestAlarmDetailVulItem struct {
	// The vulnerability ID.
	//
	// > You can call the [DescribeVulListPage](https://help.aliyun.com/document_detail/471928.html) operation to query this value.
	//
	// example:
	//
	// CVE-2023-36034
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The vulnerability name.
	//
	// > You can call the [DescribeVulListPage](https://help.aliyun.com/document_detail/471928.html) operation to query this value.
	//
	// example:
	//
	// Microsoft Edge vul
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailVulItem) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailVulItem) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulItem) GetId() *string {
	return s.Id
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulItem) GetName() *string {
	return s.Name
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulItem) SetId(v string) *CreateOpaStrategyNewRequestAlarmDetailVulItem {
	s.Id = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulItem) SetName(v string) *CreateOpaStrategyNewRequestAlarmDetailVulItem {
	s.Name = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulItem) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestAlarmDetailVulRiskClass struct {
	// The ID of the vulnerability type. Valid values:
	//
	// - **cve**: system vulnerability
	//
	// - **app**: application vulnerability
	//
	// example:
	//
	// cve
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The name of the vulnerability type. Valid values:
	//
	// - **System vulnerability**
	//
	// - **Application vulnerability**
	//
	// example:
	//
	// System vulnerability
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) GetId() *string {
	return s.Id
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) GetName() *string {
	return s.Name
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) SetId(v string) *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass {
	s.Id = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) SetName(v string) *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass {
	s.Name = &v
	return s
}

func (s *CreateOpaStrategyNewRequestAlarmDetailVulRiskClass) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestRegistryScope struct {
	// The list of excluded sources. If an image matches both an included item and an excluded item, the exclusion takes precedence.
	Exclude []*CreateOpaStrategyNewRequestRegistryScopeExclude `json:"Exclude,omitempty" xml:"Exclude,omitempty" type:"Repeated"`
	// The list of sources included in the check. If left empty, all sources are included.
	Include []*CreateOpaStrategyNewRequestRegistryScopeInclude `json:"Include,omitempty" xml:"Include,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestRegistryScope) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestRegistryScope) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestRegistryScope) GetExclude() []*CreateOpaStrategyNewRequestRegistryScopeExclude {
	return s.Exclude
}

func (s *CreateOpaStrategyNewRequestRegistryScope) GetInclude() []*CreateOpaStrategyNewRequestRegistryScopeInclude {
	return s.Include
}

func (s *CreateOpaStrategyNewRequestRegistryScope) SetExclude(v []*CreateOpaStrategyNewRequestRegistryScopeExclude) *CreateOpaStrategyNewRequestRegistryScope {
	s.Exclude = v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScope) SetInclude(v []*CreateOpaStrategyNewRequestRegistryScopeInclude) *CreateOpaStrategyNewRequestRegistryScope {
	s.Include = v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScope) Validate() error {
	if s.Exclude != nil {
		for _, item := range s.Exclude {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Include != nil {
		for _, item := range s.Include {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateOpaStrategyNewRequestRegistryScopeExclude struct {
	// The name of the ACR namespace. If only the namespace is specified, the scope covers existing and future repositories in the namespace.
	//
	// example:
	//
	// example-team
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The repository domain name in the image pull address, which can include a port. Use the domain name used when the image is actually pulled.
	//
	// example:
	//
	// registry.cn-hangzhou.aliyuncs.com
	Registry *string `json:"Registry,omitempty" xml:"Registry,omitempty"`
	// The name of the ACR repository. If specified, only this repository is matched. If omitted, the entire namespace is matched.
	//
	// example:
	//
	// order-api
	Repository *string `json:"Repository,omitempty" xml:"Repository,omitempty"`
}

func (s CreateOpaStrategyNewRequestRegistryScopeExclude) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestRegistryScopeExclude) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) GetRegistry() *string {
	return s.Registry
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) GetRepository() *string {
	return s.Repository
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) SetNamespace(v string) *CreateOpaStrategyNewRequestRegistryScopeExclude {
	s.Namespace = &v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) SetRegistry(v string) *CreateOpaStrategyNewRequestRegistryScopeExclude {
	s.Registry = &v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) SetRepository(v string) *CreateOpaStrategyNewRequestRegistryScopeExclude {
	s.Repository = &v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScopeExclude) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestRegistryScopeInclude struct {
	// The name of the ACR namespace. If only the namespace is specified, the scope covers existing and future repositories in the namespace.
	//
	// example:
	//
	// example-team
	Namespace *string `json:"Namespace,omitempty" xml:"Namespace,omitempty"`
	// The repository domain name in the image pull address, which can include a port. Use the domain name used when the image is actually pulled.
	//
	// example:
	//
	// registry.cn-hangzhou.aliyuncs.com
	Registry *string `json:"Registry,omitempty" xml:"Registry,omitempty"`
	// The name of the ACR repository. If specified, only this repository is matched. If omitted, the entire namespace is matched.
	//
	// example:
	//
	// order-api
	Repository *string `json:"Repository,omitempty" xml:"Repository,omitempty"`
}

func (s CreateOpaStrategyNewRequestRegistryScopeInclude) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestRegistryScopeInclude) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) GetNamespace() *string {
	return s.Namespace
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) GetRegistry() *string {
	return s.Registry
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) GetRepository() *string {
	return s.Repository
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) SetNamespace(v string) *CreateOpaStrategyNewRequestRegistryScopeInclude {
	s.Namespace = &v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) SetRegistry(v string) *CreateOpaStrategyNewRequestRegistryScopeInclude {
	s.Registry = &v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) SetRepository(v string) *CreateOpaStrategyNewRequestRegistryScopeInclude {
	s.Repository = &v
	return s
}

func (s *CreateOpaStrategyNewRequestRegistryScopeInclude) Validate() error {
	return dara.Validate(s)
}

type CreateOpaStrategyNewRequestScopes struct {
	// The policy instance ID in the cluster.
	//
	// 	Notice: This parameter is not required when you create a policy.</notice>
	//
	// example:
	//
	// ack-p-1
	AckPolicyInstanceId *string `json:"AckPolicyInstanceId,omitempty" xml:"AckPolicyInstanceId,omitempty"`
	// Specifies whether all namespaces are included. Valid values:
	//
	// - **1**: yes
	//
	// - **0**: no
	//
	// example:
	//
	// 1
	AllNamespace *int32 `json:"AllNamespace,omitempty" xml:"AllNamespace,omitempty"`
	// The ID of the cluster included in the policy.
	//
	// > You can call the [DescribeGroupedContainerInstances](https://help.aliyun.com/document_detail/421736.html) operation to obtain this parameter.
	//
	// example:
	//
	// cc50d***015d2
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The list of namespaces.
	//
	// 	Notice: This parameter is valid only when AllNamespace is set to 0.</notice>
	NamespaceList []*string `json:"NamespaceList,omitempty" xml:"NamespaceList,omitempty" type:"Repeated"`
}

func (s CreateOpaStrategyNewRequestScopes) String() string {
	return dara.Prettify(s)
}

func (s CreateOpaStrategyNewRequestScopes) GoString() string {
	return s.String()
}

func (s *CreateOpaStrategyNewRequestScopes) GetAckPolicyInstanceId() *string {
	return s.AckPolicyInstanceId
}

func (s *CreateOpaStrategyNewRequestScopes) GetAllNamespace() *int32 {
	return s.AllNamespace
}

func (s *CreateOpaStrategyNewRequestScopes) GetClusterId() *string {
	return s.ClusterId
}

func (s *CreateOpaStrategyNewRequestScopes) GetNamespaceList() []*string {
	return s.NamespaceList
}

func (s *CreateOpaStrategyNewRequestScopes) SetAckPolicyInstanceId(v string) *CreateOpaStrategyNewRequestScopes {
	s.AckPolicyInstanceId = &v
	return s
}

func (s *CreateOpaStrategyNewRequestScopes) SetAllNamespace(v int32) *CreateOpaStrategyNewRequestScopes {
	s.AllNamespace = &v
	return s
}

func (s *CreateOpaStrategyNewRequestScopes) SetClusterId(v string) *CreateOpaStrategyNewRequestScopes {
	s.ClusterId = &v
	return s
}

func (s *CreateOpaStrategyNewRequestScopes) SetNamespaceList(v []*string) *CreateOpaStrategyNewRequestScopes {
	s.NamespaceList = v
	return s
}

func (s *CreateOpaStrategyNewRequestScopes) Validate() error {
	return dara.Validate(s)
}
