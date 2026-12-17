// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileDetectCustomRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAssetSelectionFlag(v string) *CreateFileDetectCustomRuleRequest
	GetAssetSelectionFlag() *string
	SetBucketList(v []*string) *CreateFileDetectCustomRuleRequest
	GetBucketList() []*string
	SetDescription(v string) *CreateFileDetectCustomRuleRequest
	GetDescription() *string
	SetEventName(v string) *CreateFileDetectCustomRuleRequest
	GetEventName() *string
	SetRemark(v string) *CreateFileDetectCustomRuleRequest
	GetRemark() *string
	SetRiskLevel(v string) *CreateFileDetectCustomRuleRequest
	GetRiskLevel() *string
	SetRuleContent(v []*CreateFileDetectCustomRuleRequestRuleContent) *CreateFileDetectCustomRuleRequest
	GetRuleContent() []*CreateFileDetectCustomRuleRequestRuleContent
	SetSource(v string) *CreateFileDetectCustomRuleRequest
	GetSource() *string
	SetStatus(v int32) *CreateFileDetectCustomRuleRequest
	GetStatus() *int32
}

type CreateFileDetectCustomRuleRequest struct {
	// The asset scope. Valid values:
	//
	// - **all_bucket**: All assets.
	//
	// example:
	//
	// all_bucket
	AssetSelectionFlag *string `json:"AssetSelectionFlag,omitempty" xml:"AssetSelectionFlag,omitempty"`
	// The list of buckets to which the rule applies.
	BucketList []*string `json:"BucketList,omitempty" xml:"BucketList,omitempty" type:"Repeated"`
	// The alert description.
	//
	// example:
	//
	// Suspicious script file detected in the core business directory
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the threat tag.
	//
	// example:
	//
	// WEBSHELL
	EventName *string `json:"EventName,omitempty" xml:"EventName,omitempty"`
	// The remark.
	//
	// example:
	//
	// Detection rule for core business directories
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The risk level. Valid values:
	//
	// - **high**: High risk.
	//
	// - **medium**: Medium risk.
	//
	// - **low**: Low risk.
	//
	// example:
	//
	// high
	RiskLevel *string `json:"RiskLevel,omitempty" xml:"RiskLevel,omitempty"`
	// The rule content.
	RuleContent []*CreateFileDetectCustomRuleRequestRuleContent `json:"RuleContent,omitempty" xml:"RuleContent,omitempty" type:"Repeated"`
	// The type of the service to which the rule applies. Valid values:
	//
	// - **OSS**: Object Storage Service (OSS).
	//
	// - **NAS**: File Storage NAS.
	//
	// If you do not specify this parameter, the rule applies to file detection events of all service types.
	//
	// example:
	//
	// OSS
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The enabling status of the rule. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 0
	Status *int32 `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s CreateFileDetectCustomRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomRuleRequest) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomRuleRequest) GetAssetSelectionFlag() *string {
	return s.AssetSelectionFlag
}

func (s *CreateFileDetectCustomRuleRequest) GetBucketList() []*string {
	return s.BucketList
}

func (s *CreateFileDetectCustomRuleRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateFileDetectCustomRuleRequest) GetEventName() *string {
	return s.EventName
}

func (s *CreateFileDetectCustomRuleRequest) GetRemark() *string {
	return s.Remark
}

func (s *CreateFileDetectCustomRuleRequest) GetRiskLevel() *string {
	return s.RiskLevel
}

func (s *CreateFileDetectCustomRuleRequest) GetRuleContent() []*CreateFileDetectCustomRuleRequestRuleContent {
	return s.RuleContent
}

func (s *CreateFileDetectCustomRuleRequest) GetSource() *string {
	return s.Source
}

func (s *CreateFileDetectCustomRuleRequest) GetStatus() *int32 {
	return s.Status
}

func (s *CreateFileDetectCustomRuleRequest) SetAssetSelectionFlag(v string) *CreateFileDetectCustomRuleRequest {
	s.AssetSelectionFlag = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetBucketList(v []*string) *CreateFileDetectCustomRuleRequest {
	s.BucketList = v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetDescription(v string) *CreateFileDetectCustomRuleRequest {
	s.Description = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetEventName(v string) *CreateFileDetectCustomRuleRequest {
	s.EventName = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetRemark(v string) *CreateFileDetectCustomRuleRequest {
	s.Remark = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetRiskLevel(v string) *CreateFileDetectCustomRuleRequest {
	s.RiskLevel = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetRuleContent(v []*CreateFileDetectCustomRuleRequestRuleContent) *CreateFileDetectCustomRuleRequest {
	s.RuleContent = v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetSource(v string) *CreateFileDetectCustomRuleRequest {
	s.Source = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) SetStatus(v int32) *CreateFileDetectCustomRuleRequest {
	s.Status = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequest) Validate() error {
	if s.RuleContent != nil {
		for _, item := range s.RuleContent {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateFileDetectCustomRuleRequestRuleContent struct {
	// The type of the matching item. Valid values:
	//
	// - **md5**: The MD5 hash of the file.
	//
	// - **sha256**: The SHA-256 hash of the file.
	//
	// - **path**: The file path.
	//
	// example:
	//
	// PATH
	ItemType *string `json:"ItemType,omitempty" xml:"ItemType,omitempty"`
	// The value of the matching item.
	//
	// example:
	//
	// /root/1.sh
	ItemValue *string `json:"ItemValue,omitempty" xml:"ItemValue,omitempty"`
	// The matching operator. Valid values:
	//
	// - **str_equal**: Equal to.
	//
	// - **str_not_equal**: Not equal to.
	//
	// - **contains**: Contains.
	//
	// - **not_contains**: Does not contain.
	//
	// - **regex**: Regular expression match.
	//
	// example:
	//
	// contains
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
}

func (s CreateFileDetectCustomRuleRequestRuleContent) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomRuleRequestRuleContent) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) GetItemType() *string {
	return s.ItemType
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) GetItemValue() *string {
	return s.ItemValue
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) GetOperator() *string {
	return s.Operator
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) SetItemType(v string) *CreateFileDetectCustomRuleRequestRuleContent {
	s.ItemType = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) SetItemValue(v string) *CreateFileDetectCustomRuleRequestRuleContent {
	s.ItemValue = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) SetOperator(v string) *CreateFileDetectCustomRuleRequestRuleContent {
	s.Operator = &v
	return s
}

func (s *CreateFileDetectCustomRuleRequestRuleContent) Validate() error {
	return dara.Validate(s)
}
