// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateOpaStrategyNewShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAlarmDetailShrink(v string) *UpdateOpaStrategyNewShrinkRequest
	GetAlarmDetailShrink() *string
	SetClusterId(v string) *UpdateOpaStrategyNewShrinkRequest
	GetClusterId() *string
	SetClusterName(v string) *UpdateOpaStrategyNewShrinkRequest
	GetClusterName() *string
	SetDescription(v string) *UpdateOpaStrategyNewShrinkRequest
	GetDescription() *string
	SetImageName(v []*string) *UpdateOpaStrategyNewShrinkRequest
	GetImageName() []*string
	SetLabel(v []*string) *UpdateOpaStrategyNewShrinkRequest
	GetLabel() []*string
	SetMaliciousImage(v bool) *UpdateOpaStrategyNewShrinkRequest
	GetMaliciousImage() *bool
	SetRegistryScopeShrink(v string) *UpdateOpaStrategyNewShrinkRequest
	GetRegistryScopeShrink() *string
	SetResourceDirectoryAccountId(v int64) *UpdateOpaStrategyNewShrinkRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleAction(v int32) *UpdateOpaStrategyNewShrinkRequest
	GetRuleAction() *int32
	SetScopes(v []*UpdateOpaStrategyNewShrinkRequestScopes) *UpdateOpaStrategyNewShrinkRequest
	GetScopes() []*UpdateOpaStrategyNewShrinkRequestScopes
	SetStrategyId(v int64) *UpdateOpaStrategyNewShrinkRequest
	GetStrategyId() *int64
	SetStrategyName(v string) *UpdateOpaStrategyNewShrinkRequest
	GetStrategyName() *string
	SetStrategyTemplateId(v int64) *UpdateOpaStrategyNewShrinkRequest
	GetStrategyTemplateId() *int64
	SetUnScanedImage(v bool) *UpdateOpaStrategyNewShrinkRequest
	GetUnScanedImage() *bool
	SetWhiteList(v []*string) *UpdateOpaStrategyNewShrinkRequest
	GetWhiteList() []*string
}

type UpdateOpaStrategyNewShrinkRequest struct {
	// The details of the alert content included in the policy.
	AlarmDetailShrink *string `json:"AlarmDetail,omitempty" xml:"AlarmDetail,omitempty"`
	// Deprecated
	//
	// The cluster ID.
	//
	// 	Notice: **[Deprecated]*	- Use the Scopes parameter to specify the effective cluster scope.</notice>
	//
	// example:
	//
	// c870ec78ecbcb41d2a35c679823ef****
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// Deprecated
	//
	// The cluster name.
	//
	// 	Notice: **[Deprecated]**</notice>
	//
	// example:
	//
	// docker-law
	ClusterName *string `json:"ClusterName,omitempty" xml:"ClusterName,omitempty"`
	// The policy description.
	//
	// example:
	//
	// 4566
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The list of image names included in the policy.
	ImageName []*string `json:"ImageName,omitempty" xml:"ImageName,omitempty" type:"Repeated"`
	// The list of image tags included in the policy.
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
	// The ACR image sources to which the restriction rules apply. If omitted during creation, no source filtering is applied. If omitted during an update, the original configuration is retained.
	RegistryScopeShrink *string `json:"RegistryScope,omitempty" xml:"RegistryScope,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The action to perform when the policy is triggered. Valid values:
	//
	// - **1**: Alert.
	//
	// - **2**: Block.
	//
	// - **3**: Allow.
	//
	// example:
	//
	// 1
	RuleAction *int32 `json:"RuleAction,omitempty" xml:"RuleAction,omitempty"`
	// The scope.
	Scopes []*UpdateOpaStrategyNewShrinkRequestScopes `json:"Scopes,omitempty" xml:"Scopes,omitempty" type:"Repeated"`
	// The policy ID.
	//
	// > You can call the [ListOpaClusterStrategyNew](https://help.aliyun.com/document_detail/2623574.html) operation to obtain the value of this parameter.
	//
	// example:
	//
	// 1003
	StrategyId *int64 `json:"StrategyId,omitempty" xml:"StrategyId,omitempty"`
	// The policy name.
	//
	// example:
	//
	// test
	StrategyName *string `json:"StrategyName,omitempty" xml:"StrategyName,omitempty"`
	// The policy template ID.
	//
	// > You can call the [GetOpaStrategyTemplateSummary](https://help.aliyun.com/document_detail/2539952.html) operation to obtain the value of this parameter.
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

func (s UpdateOpaStrategyNewShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateOpaStrategyNewShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetAlarmDetailShrink() *string {
	return s.AlarmDetailShrink
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetClusterId() *string {
	return s.ClusterId
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetClusterName() *string {
	return s.ClusterName
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetImageName() []*string {
	return s.ImageName
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetLabel() []*string {
	return s.Label
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetMaliciousImage() *bool {
	return s.MaliciousImage
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetRegistryScopeShrink() *string {
	return s.RegistryScopeShrink
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetRuleAction() *int32 {
	return s.RuleAction
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetScopes() []*UpdateOpaStrategyNewShrinkRequestScopes {
	return s.Scopes
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetStrategyId() *int64 {
	return s.StrategyId
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetStrategyName() *string {
	return s.StrategyName
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetStrategyTemplateId() *int64 {
	return s.StrategyTemplateId
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetUnScanedImage() *bool {
	return s.UnScanedImage
}

func (s *UpdateOpaStrategyNewShrinkRequest) GetWhiteList() []*string {
	return s.WhiteList
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetAlarmDetailShrink(v string) *UpdateOpaStrategyNewShrinkRequest {
	s.AlarmDetailShrink = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetClusterId(v string) *UpdateOpaStrategyNewShrinkRequest {
	s.ClusterId = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetClusterName(v string) *UpdateOpaStrategyNewShrinkRequest {
	s.ClusterName = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetDescription(v string) *UpdateOpaStrategyNewShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetImageName(v []*string) *UpdateOpaStrategyNewShrinkRequest {
	s.ImageName = v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetLabel(v []*string) *UpdateOpaStrategyNewShrinkRequest {
	s.Label = v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetMaliciousImage(v bool) *UpdateOpaStrategyNewShrinkRequest {
	s.MaliciousImage = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetRegistryScopeShrink(v string) *UpdateOpaStrategyNewShrinkRequest {
	s.RegistryScopeShrink = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetResourceDirectoryAccountId(v int64) *UpdateOpaStrategyNewShrinkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetRuleAction(v int32) *UpdateOpaStrategyNewShrinkRequest {
	s.RuleAction = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetScopes(v []*UpdateOpaStrategyNewShrinkRequestScopes) *UpdateOpaStrategyNewShrinkRequest {
	s.Scopes = v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetStrategyId(v int64) *UpdateOpaStrategyNewShrinkRequest {
	s.StrategyId = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetStrategyName(v string) *UpdateOpaStrategyNewShrinkRequest {
	s.StrategyName = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetStrategyTemplateId(v int64) *UpdateOpaStrategyNewShrinkRequest {
	s.StrategyTemplateId = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetUnScanedImage(v bool) *UpdateOpaStrategyNewShrinkRequest {
	s.UnScanedImage = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) SetWhiteList(v []*string) *UpdateOpaStrategyNewShrinkRequest {
	s.WhiteList = v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequest) Validate() error {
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

type UpdateOpaStrategyNewShrinkRequestScopes struct {
	// The instance ID of the policy in the cluster.
	//
	// > You can invoke the [GetOpaStrategyDetailNew](~~GetOpaStrategyDetailNew~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// ack-1
	AckPolicyInstanceId *string `json:"AckPolicyInstanceId,omitempty" xml:"AckPolicyInstanceId,omitempty"`
	// Specifies whether to include all namespaces. Valid values:
	//
	// - **0**: No.
	//
	// - **1**: Yes.
	//
	// example:
	//
	// 1
	AllNamespace *int32 `json:"AllNamespace,omitempty" xml:"AllNamespace,omitempty"`
	// The ID of the container cluster.
	//
	// > You can call the [DescribeGroupedContainerInstances](~~DescribeGroupedContainerInstances~~) operation to obtain the value of this parameter.
	//
	// example:
	//
	// cdcb56a931c**
	ClusterId *string `json:"ClusterId,omitempty" xml:"ClusterId,omitempty"`
	// The list of namespaces.
	//
	// 	Notice: This parameter takes effect only when AllNamespace is set to 0.</notice>
	NamespaceList []*string `json:"NamespaceList,omitempty" xml:"NamespaceList,omitempty" type:"Repeated"`
}

func (s UpdateOpaStrategyNewShrinkRequestScopes) String() string {
	return dara.Prettify(s)
}

func (s UpdateOpaStrategyNewShrinkRequestScopes) GoString() string {
	return s.String()
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) GetAckPolicyInstanceId() *string {
	return s.AckPolicyInstanceId
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) GetAllNamespace() *int32 {
	return s.AllNamespace
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) GetClusterId() *string {
	return s.ClusterId
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) GetNamespaceList() []*string {
	return s.NamespaceList
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) SetAckPolicyInstanceId(v string) *UpdateOpaStrategyNewShrinkRequestScopes {
	s.AckPolicyInstanceId = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) SetAllNamespace(v int32) *UpdateOpaStrategyNewShrinkRequestScopes {
	s.AllNamespace = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) SetClusterId(v string) *UpdateOpaStrategyNewShrinkRequestScopes {
	s.ClusterId = &v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) SetNamespaceList(v []*string) *UpdateOpaStrategyNewShrinkRequestScopes {
	s.NamespaceList = v
	return s
}

func (s *UpdateOpaStrategyNewShrinkRequestScopes) Validate() error {
	return dara.Validate(s)
}
