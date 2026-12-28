// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateOrUpdateDingTalkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfigList(v string) *CreateOrUpdateDingTalkRequest
	GetConfigList() *string
	SetDingTalkLang(v string) *CreateOrUpdateDingTalkRequest
	GetDingTalkLang() *string
	SetGroupIdList(v string) *CreateOrUpdateDingTalkRequest
	GetGroupIdList() *string
	SetId(v int64) *CreateOrUpdateDingTalkRequest
	GetId() *int64
	SetIntervalTime(v int64) *CreateOrUpdateDingTalkRequest
	GetIntervalTime() *int64
	SetResourceDirectoryAccountId(v int64) *CreateOrUpdateDingTalkRequest
	GetResourceDirectoryAccountId() *int64
	SetRuleActionName(v string) *CreateOrUpdateDingTalkRequest
	GetRuleActionName() *string
	SetSendUrl(v string) *CreateOrUpdateDingTalkRequest
	GetSendUrl() *string
}

type CreateOrUpdateDingTalkRequest struct {
	// The notification scope. The value is a JSON array that contains the following keys:
	//
	// - **type**: the type of the notification scope. Valid values:
	//
	// - **configItemList**: the list of check item notification configurations. The value is a JSON array that contains the following keys:
	//
	//     - **key**: the key of the check item notification configuration.
	//
	//     - **valueList**: the values of the check item notification configuration. The value is a JSON array.
	//
	// > For more information about the valid values, refer to the supplementary parameter descriptions.
	//
	// example:
	//
	// [{"type":"sas_analysis_online-sas-operation-log-sas-event-suspicious","configItemList":[{"key":"item_level","valueList":["all"]},{"key":"event_type","valueList":["all"]}]}]
	ConfigList *string `json:"ConfigList,omitempty" xml:"ConfigList,omitempty"`
	// The language of the notification.
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	DingTalkLang *string `json:"DingTalkLang,omitempty" xml:"DingTalkLang,omitempty"`
	// The IDs of the asset groups for threat detection notifications. The value is a JSON array.
	//
	// > The value is a JSON array. You can call the [DescribeGroupStruct](~~DescribeGroupStruct~~) operation to query the IDs of the asset groups.
	//
	// example:
	//
	// ["10417151"]
	GroupIdList *string `json:"GroupIdList,omitempty" xml:"GroupIdList,omitempty"`
	// Specifies the ID of the notification chatbot to modify.
	//
	// > You can call the [DescribeDingTalk](~~DescribeDingTalk~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 1589
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The notification frequency, in seconds.
	//
	// > A value of **0*	- indicates that the notification frequency is not limited.
	//
	// example:
	//
	// 0
	IntervalTime *int64 `json:"IntervalTime,omitempty" xml:"IntervalTime,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to query the value of this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the chatbot.
	//
	// > The DingTalk notification name must be 2 to 64 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// testNotify
	RuleActionName *string `json:"RuleActionName,omitempty" xml:"RuleActionName,omitempty"`
	// The webhook URL.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://oapi.dingtalk.com/robot/send?access_token=XXX
	SendUrl *string `json:"SendUrl,omitempty" xml:"SendUrl,omitempty"`
}

func (s CreateOrUpdateDingTalkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateOrUpdateDingTalkRequest) GoString() string {
	return s.String()
}

func (s *CreateOrUpdateDingTalkRequest) GetConfigList() *string {
	return s.ConfigList
}

func (s *CreateOrUpdateDingTalkRequest) GetDingTalkLang() *string {
	return s.DingTalkLang
}

func (s *CreateOrUpdateDingTalkRequest) GetGroupIdList() *string {
	return s.GroupIdList
}

func (s *CreateOrUpdateDingTalkRequest) GetId() *int64 {
	return s.Id
}

func (s *CreateOrUpdateDingTalkRequest) GetIntervalTime() *int64 {
	return s.IntervalTime
}

func (s *CreateOrUpdateDingTalkRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *CreateOrUpdateDingTalkRequest) GetRuleActionName() *string {
	return s.RuleActionName
}

func (s *CreateOrUpdateDingTalkRequest) GetSendUrl() *string {
	return s.SendUrl
}

func (s *CreateOrUpdateDingTalkRequest) SetConfigList(v string) *CreateOrUpdateDingTalkRequest {
	s.ConfigList = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetDingTalkLang(v string) *CreateOrUpdateDingTalkRequest {
	s.DingTalkLang = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetGroupIdList(v string) *CreateOrUpdateDingTalkRequest {
	s.GroupIdList = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetId(v int64) *CreateOrUpdateDingTalkRequest {
	s.Id = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetIntervalTime(v int64) *CreateOrUpdateDingTalkRequest {
	s.IntervalTime = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetResourceDirectoryAccountId(v int64) *CreateOrUpdateDingTalkRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetRuleActionName(v string) *CreateOrUpdateDingTalkRequest {
	s.RuleActionName = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) SetSendUrl(v string) *CreateOrUpdateDingTalkRequest {
	s.SendUrl = &v
	return s
}

func (s *CreateOrUpdateDingTalkRequest) Validate() error {
	return dara.Validate(s)
}
