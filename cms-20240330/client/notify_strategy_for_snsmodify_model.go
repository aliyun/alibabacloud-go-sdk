// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iNotifyStrategyForSNSModify interface {
	dara.Model
	String() string
	GoString() string
	SetCustomTemplateEntries(v []*NotifyStrategyForSNSModifyCustomTemplateEntries) *NotifyStrategyForSNSModify
	GetCustomTemplateEntries() []*NotifyStrategyForSNSModifyCustomTemplateEntries
	SetDescription(v string) *NotifyStrategyForSNSModify
	GetDescription() *string
	SetEnableIncidentManagement(v bool) *NotifyStrategyForSNSModify
	GetEnableIncidentManagement() *bool
	SetGroupingSetting(v *NotifyStrategyForSNSModifyGroupingSetting) *NotifyStrategyForSNSModify
	GetGroupingSetting() *NotifyStrategyForSNSModifyGroupingSetting
	SetIgnoreRestoredNotification(v bool) *NotifyStrategyForSNSModify
	GetIgnoreRestoredNotification() *bool
	SetRoutes(v []*NotifyStrategyForSNSModifyRoutes) *NotifyStrategyForSNSModify
	GetRoutes() []*NotifyStrategyForSNSModifyRoutes
}

type NotifyStrategyForSNSModify struct {
	CustomTemplateEntries    []*NotifyStrategyForSNSModifyCustomTemplateEntries `json:"customTemplateEntries,omitempty" xml:"customTemplateEntries,omitempty" type:"Repeated"`
	Description              *string                                            `json:"description,omitempty" xml:"description,omitempty"`
	EnableIncidentManagement *bool                                              `json:"enableIncidentManagement,omitempty" xml:"enableIncidentManagement,omitempty"`
	// This parameter is required.
	GroupingSetting            *NotifyStrategyForSNSModifyGroupingSetting `json:"groupingSetting,omitempty" xml:"groupingSetting,omitempty" type:"Struct"`
	IgnoreRestoredNotification *bool                                      `json:"ignoreRestoredNotification,omitempty" xml:"ignoreRestoredNotification,omitempty"`
	// This parameter is required.
	Routes []*NotifyStrategyForSNSModifyRoutes `json:"routes,omitempty" xml:"routes,omitempty" type:"Repeated"`
}

func (s NotifyStrategyForSNSModify) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModify) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModify) GetCustomTemplateEntries() []*NotifyStrategyForSNSModifyCustomTemplateEntries {
	return s.CustomTemplateEntries
}

func (s *NotifyStrategyForSNSModify) GetDescription() *string {
	return s.Description
}

func (s *NotifyStrategyForSNSModify) GetEnableIncidentManagement() *bool {
	return s.EnableIncidentManagement
}

func (s *NotifyStrategyForSNSModify) GetGroupingSetting() *NotifyStrategyForSNSModifyGroupingSetting {
	return s.GroupingSetting
}

func (s *NotifyStrategyForSNSModify) GetIgnoreRestoredNotification() *bool {
	return s.IgnoreRestoredNotification
}

func (s *NotifyStrategyForSNSModify) GetRoutes() []*NotifyStrategyForSNSModifyRoutes {
	return s.Routes
}

func (s *NotifyStrategyForSNSModify) SetCustomTemplateEntries(v []*NotifyStrategyForSNSModifyCustomTemplateEntries) *NotifyStrategyForSNSModify {
	s.CustomTemplateEntries = v
	return s
}

func (s *NotifyStrategyForSNSModify) SetDescription(v string) *NotifyStrategyForSNSModify {
	s.Description = &v
	return s
}

func (s *NotifyStrategyForSNSModify) SetEnableIncidentManagement(v bool) *NotifyStrategyForSNSModify {
	s.EnableIncidentManagement = &v
	return s
}

func (s *NotifyStrategyForSNSModify) SetGroupingSetting(v *NotifyStrategyForSNSModifyGroupingSetting) *NotifyStrategyForSNSModify {
	s.GroupingSetting = v
	return s
}

func (s *NotifyStrategyForSNSModify) SetIgnoreRestoredNotification(v bool) *NotifyStrategyForSNSModify {
	s.IgnoreRestoredNotification = &v
	return s
}

func (s *NotifyStrategyForSNSModify) SetRoutes(v []*NotifyStrategyForSNSModifyRoutes) *NotifyStrategyForSNSModify {
	s.Routes = v
	return s
}

func (s *NotifyStrategyForSNSModify) Validate() error {
	if s.CustomTemplateEntries != nil {
		for _, item := range s.CustomTemplateEntries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.GroupingSetting != nil {
		if err := s.GroupingSetting.Validate(); err != nil {
			return err
		}
	}
	if s.Routes != nil {
		for _, item := range s.Routes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type NotifyStrategyForSNSModifyCustomTemplateEntries struct {
	TargetType   *string `json:"targetType,omitempty" xml:"targetType,omitempty"`
	TemplateUuid *string `json:"templateUuid,omitempty" xml:"templateUuid,omitempty"`
}

func (s NotifyStrategyForSNSModifyCustomTemplateEntries) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyCustomTemplateEntries) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyCustomTemplateEntries) GetTargetType() *string {
	return s.TargetType
}

func (s *NotifyStrategyForSNSModifyCustomTemplateEntries) GetTemplateUuid() *string {
	return s.TemplateUuid
}

func (s *NotifyStrategyForSNSModifyCustomTemplateEntries) SetTargetType(v string) *NotifyStrategyForSNSModifyCustomTemplateEntries {
	s.TargetType = &v
	return s
}

func (s *NotifyStrategyForSNSModifyCustomTemplateEntries) SetTemplateUuid(v string) *NotifyStrategyForSNSModifyCustomTemplateEntries {
	s.TemplateUuid = &v
	return s
}

func (s *NotifyStrategyForSNSModifyCustomTemplateEntries) Validate() error {
	return dara.Validate(s)
}

type NotifyStrategyForSNSModifyGroupingSetting struct {
	GroupingKeys []*string `json:"groupingKeys,omitempty" xml:"groupingKeys,omitempty" type:"Repeated"`
	PeriodMin    *int32    `json:"periodMin,omitempty" xml:"periodMin,omitempty"`
	SilenceSec   *int32    `json:"silenceSec,omitempty" xml:"silenceSec,omitempty"`
	Times        *int32    `json:"times,omitempty" xml:"times,omitempty"`
}

func (s NotifyStrategyForSNSModifyGroupingSetting) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyGroupingSetting) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) GetGroupingKeys() []*string {
	return s.GroupingKeys
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) GetPeriodMin() *int32 {
	return s.PeriodMin
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) GetSilenceSec() *int32 {
	return s.SilenceSec
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) GetTimes() *int32 {
	return s.Times
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) SetGroupingKeys(v []*string) *NotifyStrategyForSNSModifyGroupingSetting {
	s.GroupingKeys = v
	return s
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) SetPeriodMin(v int32) *NotifyStrategyForSNSModifyGroupingSetting {
	s.PeriodMin = &v
	return s
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) SetSilenceSec(v int32) *NotifyStrategyForSNSModifyGroupingSetting {
	s.SilenceSec = &v
	return s
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) SetTimes(v int32) *NotifyStrategyForSNSModifyGroupingSetting {
	s.Times = &v
	return s
}

func (s *NotifyStrategyForSNSModifyGroupingSetting) Validate() error {
	return dara.Validate(s)
}

type NotifyStrategyForSNSModifyRoutes struct {
	Channels            []*NotifyStrategyForSNSModifyRoutesChannels `json:"channels,omitempty" xml:"channels,omitempty" type:"Repeated"`
	DigitalEmployeeName *string                                     `json:"digitalEmployeeName,omitempty" xml:"digitalEmployeeName,omitempty"`
	// 通知生效时间段设置，定义在哪些天的哪个时间范围内发送通知
	EffectTimeRange *NotifyStrategyForSNSModifyRoutesEffectTimeRange `json:"effectTimeRange,omitempty" xml:"effectTimeRange,omitempty" type:"Struct"`
	EnableRca       *bool                                            `json:"enableRca,omitempty" xml:"enableRca,omitempty"`
	FilterSetting   *NotifyStrategyForSNSModifyRoutesFilterSetting   `json:"filterSetting,omitempty" xml:"filterSetting,omitempty" type:"Struct"`
	Severities      []*string                                        `json:"severities,omitempty" xml:"severities,omitempty" type:"Repeated"`
}

func (s NotifyStrategyForSNSModifyRoutes) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyRoutes) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyRoutes) GetChannels() []*NotifyStrategyForSNSModifyRoutesChannels {
	return s.Channels
}

func (s *NotifyStrategyForSNSModifyRoutes) GetDigitalEmployeeName() *string {
	return s.DigitalEmployeeName
}

func (s *NotifyStrategyForSNSModifyRoutes) GetEffectTimeRange() *NotifyStrategyForSNSModifyRoutesEffectTimeRange {
	return s.EffectTimeRange
}

func (s *NotifyStrategyForSNSModifyRoutes) GetEnableRca() *bool {
	return s.EnableRca
}

func (s *NotifyStrategyForSNSModifyRoutes) GetFilterSetting() *NotifyStrategyForSNSModifyRoutesFilterSetting {
	return s.FilterSetting
}

func (s *NotifyStrategyForSNSModifyRoutes) GetSeverities() []*string {
	return s.Severities
}

func (s *NotifyStrategyForSNSModifyRoutes) SetChannels(v []*NotifyStrategyForSNSModifyRoutesChannels) *NotifyStrategyForSNSModifyRoutes {
	s.Channels = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutes) SetDigitalEmployeeName(v string) *NotifyStrategyForSNSModifyRoutes {
	s.DigitalEmployeeName = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutes) SetEffectTimeRange(v *NotifyStrategyForSNSModifyRoutesEffectTimeRange) *NotifyStrategyForSNSModifyRoutes {
	s.EffectTimeRange = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutes) SetEnableRca(v bool) *NotifyStrategyForSNSModifyRoutes {
	s.EnableRca = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutes) SetFilterSetting(v *NotifyStrategyForSNSModifyRoutesFilterSetting) *NotifyStrategyForSNSModifyRoutes {
	s.FilterSetting = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutes) SetSeverities(v []*string) *NotifyStrategyForSNSModifyRoutes {
	s.Severities = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutes) Validate() error {
	if s.Channels != nil {
		for _, item := range s.Channels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.EffectTimeRange != nil {
		if err := s.EffectTimeRange.Validate(); err != nil {
			return err
		}
	}
	if s.FilterSetting != nil {
		if err := s.FilterSetting.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type NotifyStrategyForSNSModifyRoutesChannels struct {
	// 通知渠道类型，必须为以下大写枚举值之一：DING（钉钉机器人）、WEIXIN（企业微信机器人）、FEISHU（飞书机器人）、SLACK、TEAMS、WEBHOOK（自定义 Webhook）、CONTACT（联系人，需配合 enabledSubChannels 指定子渠道）、GROUP（联系人组）、DUTY（值班表）、DING_COOL_APP（钉钉酷应用）。注意：不支持 EMAIL/SMS 等小写值，邮件/短信/电话通知请使用 channelType=CONTACT 并在 enabledSubChannels 中指定 EMAIL/SMS/VOICE。
	//
	// This parameter is required.
	//
	// example:
	//
	// WEBHOOK
	ChannelType *string `json:"channelType,omitempty" xml:"channelType,omitempty"`
	// 仅当 channelType 为 CONTACT/GROUP/DUTY 时必填。可选值：EMAIL（邮件）、SMS（短信）、VOICE（电话）、DING（钉钉工作通知）、WEIXIN（企微消息）、FEISHU（飞书消息）、WEBHOOK。例如要邮件+短信通知联系人，设 channelType=CONTACT, enabledSubChannels=["EMAIL","SMS"]。其他 channelType（如 WEBHOOK/DING）无需设置此字段。
	//
	// example:
	//
	// ["EMAIL","SMS"]
	EnabledSubChannels []*string `json:"enabledSubChannels,omitempty" xml:"enabledSubChannels,omitempty" type:"Repeated"`
	// 接收方标识列表。WEBHOOK 类型填 webhook uuid；DING/WEIXIN/FEISHU 填机器人 uuid；CONTACT 填联系人 ID；GROUP 填联系人组 ID；DUTY 填排班 uuid。至少一个元素。
	//
	// This parameter is required.
	//
	// example:
	//
	// ["my-webhook-uuid"]
	Receivers []*string `json:"receivers,omitempty" xml:"receivers,omitempty" type:"Repeated"`
}

func (s NotifyStrategyForSNSModifyRoutesChannels) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyRoutesChannels) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) GetChannelType() *string {
	return s.ChannelType
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) GetEnabledSubChannels() []*string {
	return s.EnabledSubChannels
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) GetReceivers() []*string {
	return s.Receivers
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) SetChannelType(v string) *NotifyStrategyForSNSModifyRoutesChannels {
	s.ChannelType = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) SetEnabledSubChannels(v []*string) *NotifyStrategyForSNSModifyRoutesChannels {
	s.EnabledSubChannels = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) SetReceivers(v []*string) *NotifyStrategyForSNSModifyRoutesChannels {
	s.Receivers = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesChannels) Validate() error {
	return dara.Validate(s)
}

type NotifyStrategyForSNSModifyRoutesEffectTimeRange struct {
	// 一周中哪几天生效，数组元素取值范围 0-6（0=周日，1=周一，2=周二...6=周六）。注意：不支持 7，最大值为 6。全周生效示例：[0,1,2,3,4,5,6]；仅工作日：[1,2,3,4,5]
	//
	// example:
	//
	// [0,1,2,3,4,5,6]
	DayInWeek []*int32 `json:"dayInWeek,omitempty" xml:"dayInWeek,omitempty" type:"Repeated"`
	// 当天结束时间，从00:00起的分钟数，范围 0-1439（23*60+59=1439 表示 23:59）
	//
	// example:
	//
	// 1439
	EndTimeInMinute *int32 `json:"endTimeInMinute,omitempty" xml:"endTimeInMinute,omitempty"`
	// 当天开始时间，从00:00起的分钟数，范围 0-1439（0 表示 00:00）
	//
	// example:
	//
	// 0
	StartTimeInMinute *int32 `json:"startTimeInMinute,omitempty" xml:"startTimeInMinute,omitempty"`
	// IANA 时区标识，如 Asia/Shanghai、America/Los_Angeles
	//
	// example:
	//
	// Asia/Shanghai
	TimeZone *string `json:"timeZone,omitempty" xml:"timeZone,omitempty"`
}

func (s NotifyStrategyForSNSModifyRoutesEffectTimeRange) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyRoutesEffectTimeRange) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) GetDayInWeek() []*int32 {
	return s.DayInWeek
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) GetEndTimeInMinute() *int32 {
	return s.EndTimeInMinute
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) GetStartTimeInMinute() *int32 {
	return s.StartTimeInMinute
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) GetTimeZone() *string {
	return s.TimeZone
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) SetDayInWeek(v []*int32) *NotifyStrategyForSNSModifyRoutesEffectTimeRange {
	s.DayInWeek = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) SetEndTimeInMinute(v int32) *NotifyStrategyForSNSModifyRoutesEffectTimeRange {
	s.EndTimeInMinute = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) SetStartTimeInMinute(v int32) *NotifyStrategyForSNSModifyRoutesEffectTimeRange {
	s.StartTimeInMinute = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) SetTimeZone(v string) *NotifyStrategyForSNSModifyRoutesEffectTimeRange {
	s.TimeZone = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesEffectTimeRange) Validate() error {
	return dara.Validate(s)
}

type NotifyStrategyForSNSModifyRoutesFilterSetting struct {
	Conditions []*NotifyStrategyForSNSModifyRoutesFilterSettingConditions `json:"conditions,omitempty" xml:"conditions,omitempty" type:"Repeated"`
	Expression *string                                                    `json:"expression,omitempty" xml:"expression,omitempty"`
	Relation   *string                                                    `json:"relation,omitempty" xml:"relation,omitempty"`
}

func (s NotifyStrategyForSNSModifyRoutesFilterSetting) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyRoutesFilterSetting) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) GetConditions() []*NotifyStrategyForSNSModifyRoutesFilterSettingConditions {
	return s.Conditions
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) GetExpression() *string {
	return s.Expression
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) GetRelation() *string {
	return s.Relation
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) SetConditions(v []*NotifyStrategyForSNSModifyRoutesFilterSettingConditions) *NotifyStrategyForSNSModifyRoutesFilterSetting {
	s.Conditions = v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) SetExpression(v string) *NotifyStrategyForSNSModifyRoutesFilterSetting {
	s.Expression = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) SetRelation(v string) *NotifyStrategyForSNSModifyRoutesFilterSetting {
	s.Relation = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSetting) Validate() error {
	if s.Conditions != nil {
		for _, item := range s.Conditions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type NotifyStrategyForSNSModifyRoutesFilterSettingConditions struct {
	Field *string `json:"field,omitempty" xml:"field,omitempty"`
	Op    *string `json:"op,omitempty" xml:"op,omitempty"`
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s NotifyStrategyForSNSModifyRoutesFilterSettingConditions) String() string {
	return dara.Prettify(s)
}

func (s NotifyStrategyForSNSModifyRoutesFilterSettingConditions) GoString() string {
	return s.String()
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) GetField() *string {
	return s.Field
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) GetOp() *string {
	return s.Op
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) GetValue() *string {
	return s.Value
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) SetField(v string) *NotifyStrategyForSNSModifyRoutesFilterSettingConditions {
	s.Field = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) SetOp(v string) *NotifyStrategyForSNSModifyRoutesFilterSettingConditions {
	s.Op = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) SetValue(v string) *NotifyStrategyForSNSModifyRoutesFilterSettingConditions {
	s.Value = &v
	return s
}

func (s *NotifyStrategyForSNSModifyRoutesFilterSettingConditions) Validate() error {
	return dara.Validate(s)
}
