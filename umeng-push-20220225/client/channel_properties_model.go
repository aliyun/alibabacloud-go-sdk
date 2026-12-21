// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChannelProperties interface {
	dara.Model
	String() string
	GoString() string
	SetChannelActivity(v string) *ChannelProperties
	GetChannelActivity() *string
	SetChannelFcm(v string) *ChannelProperties
	GetChannelFcm() *string
	SetHarmonyChannelCategory(v string) *ChannelProperties
	GetHarmonyChannelCategory() *string
	SetHuaweiChannelCategory(v string) *ChannelProperties
	GetHuaweiChannelCategory() *string
	SetHuaweiChannelImportance(v string) *ChannelProperties
	GetHuaweiChannelImportance() *string
	SetHuaweiMessageUrgency(v string) *ChannelProperties
	GetHuaweiMessageUrgency() *string
	SetMainActivity(v string) *ChannelProperties
	GetMainActivity() *string
	SetOppoCategory(v string) *ChannelProperties
	GetOppoCategory() *string
	SetOppoChannelId(v string) *ChannelProperties
	GetOppoChannelId() *string
	SetOppoMsgTemplate(v map[string]interface{}) *ChannelProperties
	GetOppoMsgTemplate() map[string]interface{}
	SetOppoNotifyLevel(v string) *ChannelProperties
	GetOppoNotifyLevel() *string
	SetUseHuaweiMessage(v string) *ChannelProperties
	GetUseHuaweiMessage() *string
	SetUseHuaweiPlainMessage(v string) *ChannelProperties
	GetUseHuaweiPlainMessage() *string
	SetVivoAddBadge(v string) *ChannelProperties
	GetVivoAddBadge() *string
	SetVivoCategory(v string) *ChannelProperties
	GetVivoCategory() *string
	SetVivoPushMode(v string) *ChannelProperties
	GetVivoPushMode() *string
	SetVivoTemplateId(v string) *ChannelProperties
	GetVivoTemplateId() *string
	SetVivoTemplateParams(v map[string]interface{}) *ChannelProperties
	GetVivoTemplateParams() map[string]interface{}
	SetXiaomiChannelId(v string) *ChannelProperties
	GetXiaomiChannelId() *string
	SetXiaomiExtraProperties(v map[string]interface{}) *ChannelProperties
	GetXiaomiExtraProperties() map[string]interface{}
}

type ChannelProperties struct {
	ChannelActivity         *string `json:"channelActivity,omitempty" xml:"channelActivity,omitempty"`
	ChannelFcm              *string `json:"channelFcm,omitempty" xml:"channelFcm,omitempty"`
	HarmonyChannelCategory  *string `json:"harmonyChannelCategory,omitempty" xml:"harmonyChannelCategory,omitempty"`
	HuaweiChannelCategory   *string `json:"huaweiChannelCategory,omitempty" xml:"huaweiChannelCategory,omitempty"`
	HuaweiChannelImportance *string `json:"huaweiChannelImportance,omitempty" xml:"huaweiChannelImportance,omitempty"`
	// example:
	//
	// 取值为"NORMAL"和"HIGH",默认为”NORMAL”
	HuaweiMessageUrgency *string `json:"huaweiMessageUrgency,omitempty" xml:"huaweiMessageUrgency,omitempty"`
	MainActivity         *string `json:"mainActivity,omitempty" xml:"mainActivity,omitempty"`
	OppoCategory         *string `json:"oppoCategory,omitempty" xml:"oppoCategory,omitempty"`
	OppoChannelId        *string `json:"oppoChannelId,omitempty" xml:"oppoChannelId,omitempty"`
	// example:
	//
	// {"private_msg_template_id":"oppo_template_id","private_title_parameters":{"city":"北京"},"private_content_parameters":{"cityCode":123,"userName":"Tome"}}
	OppoMsgTemplate map[string]interface{} `json:"oppoMsgTemplate,omitempty" xml:"oppoMsgTemplate,omitempty"`
	OppoNotifyLevel *string                `json:"oppoNotifyLevel,omitempty" xml:"oppoNotifyLevel,omitempty"`
	// example:
	//
	// "true" ,默认为"false"，可不填
	UseHuaweiMessage *string `json:"useHuaweiMessage,omitempty" xml:"useHuaweiMessage,omitempty"`
	// example:
	//
	// true
	UseHuaweiPlainMessage *string `json:"useHuaweiPlainMessage,omitempty" xml:"useHuaweiPlainMessage,omitempty"`
	// example:
	//
	// "true",默认"false"
	VivoAddBadge *string `json:"vivoAddBadge,omitempty" xml:"vivoAddBadge,omitempty"`
	VivoCategory *string `json:"vivoCategory,omitempty" xml:"vivoCategory,omitempty"`
	VivoPushMode *string `json:"vivoPushMode,omitempty" xml:"vivoPushMode,omitempty"`
	// example:
	//
	// 发送模版消息时必填，此时vivoCategory不用填
	VivoTemplateId *string `json:"vivoTemplateId,omitempty" xml:"vivoTemplateId,omitempty"`
	// example:
	//
	// 格式为{"key1":"v1","key2":"v2"}
	VivoTemplateParams map[string]interface{} `json:"vivoTemplateParams,omitempty" xml:"vivoTemplateParams,omitempty"`
	XiaomiChannelId    *string                `json:"xiaomiChannelId,omitempty" xml:"xiaomiChannelId,omitempty"`
	// example:
	//
	// {"template_id":"abc","template_param":{"name":"lily"}}
	XiaomiExtraProperties map[string]interface{} `json:"xiaomiExtraProperties,omitempty" xml:"xiaomiExtraProperties,omitempty"`
}

func (s ChannelProperties) String() string {
	return dara.Prettify(s)
}

func (s ChannelProperties) GoString() string {
	return s.String()
}

func (s *ChannelProperties) GetChannelActivity() *string {
	return s.ChannelActivity
}

func (s *ChannelProperties) GetChannelFcm() *string {
	return s.ChannelFcm
}

func (s *ChannelProperties) GetHarmonyChannelCategory() *string {
	return s.HarmonyChannelCategory
}

func (s *ChannelProperties) GetHuaweiChannelCategory() *string {
	return s.HuaweiChannelCategory
}

func (s *ChannelProperties) GetHuaweiChannelImportance() *string {
	return s.HuaweiChannelImportance
}

func (s *ChannelProperties) GetHuaweiMessageUrgency() *string {
	return s.HuaweiMessageUrgency
}

func (s *ChannelProperties) GetMainActivity() *string {
	return s.MainActivity
}

func (s *ChannelProperties) GetOppoCategory() *string {
	return s.OppoCategory
}

func (s *ChannelProperties) GetOppoChannelId() *string {
	return s.OppoChannelId
}

func (s *ChannelProperties) GetOppoMsgTemplate() map[string]interface{} {
	return s.OppoMsgTemplate
}

func (s *ChannelProperties) GetOppoNotifyLevel() *string {
	return s.OppoNotifyLevel
}

func (s *ChannelProperties) GetUseHuaweiMessage() *string {
	return s.UseHuaweiMessage
}

func (s *ChannelProperties) GetUseHuaweiPlainMessage() *string {
	return s.UseHuaweiPlainMessage
}

func (s *ChannelProperties) GetVivoAddBadge() *string {
	return s.VivoAddBadge
}

func (s *ChannelProperties) GetVivoCategory() *string {
	return s.VivoCategory
}

func (s *ChannelProperties) GetVivoPushMode() *string {
	return s.VivoPushMode
}

func (s *ChannelProperties) GetVivoTemplateId() *string {
	return s.VivoTemplateId
}

func (s *ChannelProperties) GetVivoTemplateParams() map[string]interface{} {
	return s.VivoTemplateParams
}

func (s *ChannelProperties) GetXiaomiChannelId() *string {
	return s.XiaomiChannelId
}

func (s *ChannelProperties) GetXiaomiExtraProperties() map[string]interface{} {
	return s.XiaomiExtraProperties
}

func (s *ChannelProperties) SetChannelActivity(v string) *ChannelProperties {
	s.ChannelActivity = &v
	return s
}

func (s *ChannelProperties) SetChannelFcm(v string) *ChannelProperties {
	s.ChannelFcm = &v
	return s
}

func (s *ChannelProperties) SetHarmonyChannelCategory(v string) *ChannelProperties {
	s.HarmonyChannelCategory = &v
	return s
}

func (s *ChannelProperties) SetHuaweiChannelCategory(v string) *ChannelProperties {
	s.HuaweiChannelCategory = &v
	return s
}

func (s *ChannelProperties) SetHuaweiChannelImportance(v string) *ChannelProperties {
	s.HuaweiChannelImportance = &v
	return s
}

func (s *ChannelProperties) SetHuaweiMessageUrgency(v string) *ChannelProperties {
	s.HuaweiMessageUrgency = &v
	return s
}

func (s *ChannelProperties) SetMainActivity(v string) *ChannelProperties {
	s.MainActivity = &v
	return s
}

func (s *ChannelProperties) SetOppoCategory(v string) *ChannelProperties {
	s.OppoCategory = &v
	return s
}

func (s *ChannelProperties) SetOppoChannelId(v string) *ChannelProperties {
	s.OppoChannelId = &v
	return s
}

func (s *ChannelProperties) SetOppoMsgTemplate(v map[string]interface{}) *ChannelProperties {
	s.OppoMsgTemplate = v
	return s
}

func (s *ChannelProperties) SetOppoNotifyLevel(v string) *ChannelProperties {
	s.OppoNotifyLevel = &v
	return s
}

func (s *ChannelProperties) SetUseHuaweiMessage(v string) *ChannelProperties {
	s.UseHuaweiMessage = &v
	return s
}

func (s *ChannelProperties) SetUseHuaweiPlainMessage(v string) *ChannelProperties {
	s.UseHuaweiPlainMessage = &v
	return s
}

func (s *ChannelProperties) SetVivoAddBadge(v string) *ChannelProperties {
	s.VivoAddBadge = &v
	return s
}

func (s *ChannelProperties) SetVivoCategory(v string) *ChannelProperties {
	s.VivoCategory = &v
	return s
}

func (s *ChannelProperties) SetVivoPushMode(v string) *ChannelProperties {
	s.VivoPushMode = &v
	return s
}

func (s *ChannelProperties) SetVivoTemplateId(v string) *ChannelProperties {
	s.VivoTemplateId = &v
	return s
}

func (s *ChannelProperties) SetVivoTemplateParams(v map[string]interface{}) *ChannelProperties {
	s.VivoTemplateParams = v
	return s
}

func (s *ChannelProperties) SetXiaomiChannelId(v string) *ChannelProperties {
	s.XiaomiChannelId = &v
	return s
}

func (s *ChannelProperties) SetXiaomiExtraProperties(v map[string]interface{}) *ChannelProperties {
	s.XiaomiExtraProperties = v
	return s
}

func (s *ChannelProperties) Validate() error {
	return dara.Validate(s)
}
