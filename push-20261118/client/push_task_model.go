// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPushTask interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *PushTask
	GetAction() *string
	SetMessage(v *PushTaskMessage) *PushTask
	GetMessage() *PushTaskMessage
	SetNotification(v *PushTaskNotification) *PushTask
	GetNotification() *PushTaskNotification
	SetOptions(v *PushTaskOptions) *PushTask
	GetOptions() *PushTaskOptions
	SetTarget(v *PushTaskTarget) *PushTask
	GetTarget() *PushTaskTarget
}

type PushTask struct {
	// 推送任务的执行方式。取值：PUSH_IMMEDIATELY（立即推送）、SCHEDULED_PUSH（定时推送）、CREATE_CONTINUOUS_PUSH（创建持续推送任务）、CONTINUOUS_PUSH（持续推送追加目标）。
	//
	// example:
	//
	// PUSH_IMMEDIATELY
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// 应用内透传消息配置，送达终端后由客户端 SDK 回调应用逻辑，系统不自动弹出通知栏。
	Message *PushTaskMessage `json:"Message,omitempty" xml:"Message,omitempty" type:"Struct"`
	// 系统通知栏展示文案及 iOS、Android 各平台扩展参数。
	Notification *PushTaskNotification `json:"Notification,omitempty" xml:"Notification,omitempty" type:"Struct"`
	// 推送通道范围、定时与过期时间及批次号配置。
	Options *PushTaskOptions `json:"Options,omitempty" xml:"Options,omitempty" type:"Struct"`
	// 推送目标设备或人群的筛选条件。
	Target *PushTaskTarget `json:"Target,omitempty" xml:"Target,omitempty" type:"Struct"`
}

func (s PushTask) String() string {
	return dara.Prettify(s)
}

func (s PushTask) GoString() string {
	return s.String()
}

func (s *PushTask) GetAction() *string {
	return s.Action
}

func (s *PushTask) GetMessage() *PushTaskMessage {
	return s.Message
}

func (s *PushTask) GetNotification() *PushTaskNotification {
	return s.Notification
}

func (s *PushTask) GetOptions() *PushTaskOptions {
	return s.Options
}

func (s *PushTask) GetTarget() *PushTaskTarget {
	return s.Target
}

func (s *PushTask) SetAction(v string) *PushTask {
	s.Action = &v
	return s
}

func (s *PushTask) SetMessage(v *PushTaskMessage) *PushTask {
	s.Message = v
	return s
}

func (s *PushTask) SetNotification(v *PushTaskNotification) *PushTask {
	s.Notification = v
	return s
}

func (s *PushTask) SetOptions(v *PushTaskOptions) *PushTask {
	s.Options = v
	return s
}

func (s *PushTask) SetTarget(v *PushTaskTarget) *PushTask {
	s.Target = v
	return s
}

func (s *PushTask) Validate() error {
	if s.Message != nil {
		if err := s.Message.Validate(); err != nil {
			return err
		}
	}
	if s.Notification != nil {
		if err := s.Notification.Validate(); err != nil {
			return err
		}
	}
	if s.Options != nil {
		if err := s.Options.Validate(); err != nil {
			return err
		}
	}
	if s.Target != nil {
		if err := s.Target.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PushTaskMessage struct {
	// 应用内透传消息的正文或自定义业务 JSON 字符串。
	//
	// example:
	//
	// {"orderId":"202612010001"}
	Body *string `json:"Body,omitempty" xml:"Body,omitempty"`
	// 应用内透传消息的标题文本。
	//
	// example:
	//
	// 订单状态变更
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s PushTaskMessage) String() string {
	return dara.Prettify(s)
}

func (s PushTaskMessage) GoString() string {
	return s.String()
}

func (s *PushTaskMessage) GetBody() *string {
	return s.Body
}

func (s *PushTaskMessage) GetTitle() *string {
	return s.Title
}

func (s *PushTaskMessage) SetBody(v string) *PushTaskMessage {
	s.Body = &v
	return s
}

func (s *PushTaskMessage) SetTitle(v string) *PushTaskMessage {
	s.Title = &v
	return s
}

func (s *PushTaskMessage) Validate() error {
	return dara.Validate(s)
}

type PushTaskNotification struct {
	// Android 平台通知栏展示样式、角标及各通道行为配置。
	Android *PushTaskNotificationAndroid `json:"Android,omitempty" xml:"Android,omitempty" type:"Struct"`
	// 客户端系统通知栏展示的正文内容。
	//
	// example:
	//
	// 您有一条新的系统通知，请点击查看。
	Body *string `json:"Body,omitempty" xml:"Body,omitempty"`
	// iOS 平台（APNs）通知栏样式、角标、静默推送与实时活动配置。
	Ios *PushTaskNotificationIos `json:"Ios,omitempty" xml:"Ios,omitempty" type:"Struct"`
	// 客户端系统通知栏展示的主标题。
	//
	// example:
	//
	// 新消息提醒
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s PushTaskNotification) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotification) GoString() string {
	return s.String()
}

func (s *PushTaskNotification) GetAndroid() *PushTaskNotificationAndroid {
	return s.Android
}

func (s *PushTaskNotification) GetBody() *string {
	return s.Body
}

func (s *PushTaskNotification) GetIos() *PushTaskNotificationIos {
	return s.Ios
}

func (s *PushTaskNotification) GetTitle() *string {
	return s.Title
}

func (s *PushTaskNotification) SetAndroid(v *PushTaskNotificationAndroid) *PushTaskNotification {
	s.Android = v
	return s
}

func (s *PushTaskNotification) SetBody(v string) *PushTaskNotification {
	s.Body = &v
	return s
}

func (s *PushTaskNotification) SetIos(v *PushTaskNotificationIos) *PushTaskNotification {
	s.Ios = v
	return s
}

func (s *PushTaskNotification) SetTitle(v string) *PushTaskNotification {
	s.Title = &v
	return s
}

func (s *PushTaskNotification) Validate() error {
	if s.Android != nil {
		if err := s.Android.Validate(); err != nil {
			return err
		}
	}
	if s.Ios != nil {
		if err := s.Ios.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PushTaskNotificationAndroid struct {
	// 华为等厂商桌面更新应用角标时关联的应用主入口 Activity 类名。
	//
	// example:
	//
	// com.example.app.MainActivity
	BadgeActivity *string `json:"BadgeActivity,omitempty" xml:"BadgeActivity,omitempty"`
	// 在 Android 桌面应用图标当前角标数基础上累加的数值。
	//
	// example:
	//
	// 1
	BadgeAddNum *int32 `json:"BadgeAddNum,omitempty" xml:"BadgeAddNum,omitempty"`
	// 直接设置 Android 桌面应用图标角标显示的数字。
	//
	// example:
	//
	// 1
	BadgeSetNum *int32 `json:"BadgeSetNum,omitempty" xml:"BadgeSetNum,omitempty"`
	// Android 8.0 及以上客户端注册的 NotificationChannel ID。
	//
	// example:
	//
	// default_channel
	ChannelId *string `json:"ChannelId,omitempty" xml:"ChannelId,omitempty"`
	// 随通知传递给 Android 客户端的自定义键值 JSON 对象字符串。
	//
	// example:
	//
	// {"page":"detail","id":"1001"}
	ExtParameters *string `json:"ExtParameters,omitempty" xml:"ExtParameters,omitempty"`
	// Android 通知栏归组展示的分组标识。
	//
	// example:
	//
	// group_order
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// Android 通知栏右侧大图标（LargeIcon）的 HTTPS 地址。
	//
	// example:
	//
	// https://example.com/thumb.png
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// 当 RenderStyle 为 MULTI_LINE 时通知栏逐行展示的文本列表。
	InboxContent []*string `json:"InboxContent,omitempty" xml:"InboxContent,omitempty" type:"Repeated"`
	// Android 客户端 res/raw 目录下预置的自定义提示音资源名。
	//
	// example:
	//
	// notify_sound
	Music *string `json:"Music,omitempty" xml:"Music,omitempty"`
	// Android 客户端通知栏消息 ID，相同 ID 的新通知会覆盖旧通知。
	//
	// example:
	//
	// 1001
	NotifyId *int32 `json:"NotifyId,omitempty" xml:"NotifyId,omitempty"`
	// 针对自有长连（Accs）及各 Android 厂商通道的高级差异化参数。
	Options *PushTaskNotificationAndroidOptions `json:"Options,omitempty" xml:"Options,omitempty" type:"Struct"`
	// 当 RenderStyle 为 BIG_PICTURE 时展示的大图 HTTPS 地址。
	//
	// example:
	//
	// https://example.com/banner.jpg
	PictureUrl *string `json:"PictureUrl,omitempty" xml:"PictureUrl,omitempty"`
	// Android 通知栏渲染样式，支持 NORMAL、BIG_TEXT、BIG_PICTURE、MULTI_LINE。
	//
	// example:
	//
	// NORMAL
	RenderStyle *string `json:"RenderStyle,omitempty" xml:"RenderStyle,omitempty"`
	// 是否将该通知标记为厂商通道测试消息。
	TestMessage *bool `json:"TestMessage,omitempty" xml:"TestMessage,omitempty"`
	// Android 离线厂商通道点击通知时唤起的客户端 Activity 完整类名。
	//
	// example:
	//
	// com.example.app.PopupPushActivity
	VendorChannelActivity *string `json:"VendorChannelActivity,omitempty" xml:"VendorChannelActivity,omitempty"`
}

func (s PushTaskNotificationAndroid) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationAndroid) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationAndroid) GetBadgeActivity() *string {
	return s.BadgeActivity
}

func (s *PushTaskNotificationAndroid) GetBadgeAddNum() *int32 {
	return s.BadgeAddNum
}

func (s *PushTaskNotificationAndroid) GetBadgeSetNum() *int32 {
	return s.BadgeSetNum
}

func (s *PushTaskNotificationAndroid) GetChannelId() *string {
	return s.ChannelId
}

func (s *PushTaskNotificationAndroid) GetExtParameters() *string {
	return s.ExtParameters
}

func (s *PushTaskNotificationAndroid) GetGroupId() *string {
	return s.GroupId
}

func (s *PushTaskNotificationAndroid) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *PushTaskNotificationAndroid) GetInboxContent() []*string {
	return s.InboxContent
}

func (s *PushTaskNotificationAndroid) GetMusic() *string {
	return s.Music
}

func (s *PushTaskNotificationAndroid) GetNotifyId() *int32 {
	return s.NotifyId
}

func (s *PushTaskNotificationAndroid) GetOptions() *PushTaskNotificationAndroidOptions {
	return s.Options
}

func (s *PushTaskNotificationAndroid) GetPictureUrl() *string {
	return s.PictureUrl
}

func (s *PushTaskNotificationAndroid) GetRenderStyle() *string {
	return s.RenderStyle
}

func (s *PushTaskNotificationAndroid) GetTestMessage() *bool {
	return s.TestMessage
}

func (s *PushTaskNotificationAndroid) GetVendorChannelActivity() *string {
	return s.VendorChannelActivity
}

func (s *PushTaskNotificationAndroid) SetBadgeActivity(v string) *PushTaskNotificationAndroid {
	s.BadgeActivity = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetBadgeAddNum(v int32) *PushTaskNotificationAndroid {
	s.BadgeAddNum = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetBadgeSetNum(v int32) *PushTaskNotificationAndroid {
	s.BadgeSetNum = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetChannelId(v string) *PushTaskNotificationAndroid {
	s.ChannelId = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetExtParameters(v string) *PushTaskNotificationAndroid {
	s.ExtParameters = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetGroupId(v string) *PushTaskNotificationAndroid {
	s.GroupId = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetImageUrl(v string) *PushTaskNotificationAndroid {
	s.ImageUrl = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetInboxContent(v []*string) *PushTaskNotificationAndroid {
	s.InboxContent = v
	return s
}

func (s *PushTaskNotificationAndroid) SetMusic(v string) *PushTaskNotificationAndroid {
	s.Music = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetNotifyId(v int32) *PushTaskNotificationAndroid {
	s.NotifyId = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetOptions(v *PushTaskNotificationAndroidOptions) *PushTaskNotificationAndroid {
	s.Options = v
	return s
}

func (s *PushTaskNotificationAndroid) SetPictureUrl(v string) *PushTaskNotificationAndroid {
	s.PictureUrl = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetRenderStyle(v string) *PushTaskNotificationAndroid {
	s.RenderStyle = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetTestMessage(v bool) *PushTaskNotificationAndroid {
	s.TestMessage = &v
	return s
}

func (s *PushTaskNotificationAndroid) SetVendorChannelActivity(v string) *PushTaskNotificationAndroid {
	s.VendorChannelActivity = &v
	return s
}

func (s *PushTaskNotificationAndroid) Validate() error {
	if s.Options != nil {
		if err := s.Options.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PushTaskNotificationAndroidOptions struct {
	// Android 自有长连通道在线下发通知时的点击行为与提醒参数。
	Accs *PushTaskNotificationAndroidOptionsAccs `json:"Accs,omitempty" xml:"Accs,omitempty" type:"Struct"`
	// 荣耀 Push 厂商通道专属分类配置。
	Honor *PushTaskNotificationAndroidOptionsHonor `json:"Honor,omitempty" xml:"Honor,omitempty" type:"Struct"`
	// 华为 HMS Push 厂商通道专属分类、回执与实况窗配置。
	Huawei *PushTaskNotificationAndroidOptionsHuawei `json:"Huawei,omitempty" xml:"Huawei,omitempty" type:"Struct"`
	// OPPO Push 厂商通道专属分类、私信模板与流体云配置。
	Oppo *PushTaskNotificationAndroidOptionsOppo `json:"Oppo,omitempty" xml:"Oppo,omitempty" type:"Struct"`
}

func (s PushTaskNotificationAndroidOptions) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationAndroidOptions) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationAndroidOptions) GetAccs() *PushTaskNotificationAndroidOptionsAccs {
	return s.Accs
}

func (s *PushTaskNotificationAndroidOptions) GetHonor() *PushTaskNotificationAndroidOptionsHonor {
	return s.Honor
}

func (s *PushTaskNotificationAndroidOptions) GetHuawei() *PushTaskNotificationAndroidOptionsHuawei {
	return s.Huawei
}

func (s *PushTaskNotificationAndroidOptions) GetOppo() *PushTaskNotificationAndroidOptionsOppo {
	return s.Oppo
}

func (s *PushTaskNotificationAndroidOptions) SetAccs(v *PushTaskNotificationAndroidOptionsAccs) *PushTaskNotificationAndroidOptions {
	s.Accs = v
	return s
}

func (s *PushTaskNotificationAndroidOptions) SetHonor(v *PushTaskNotificationAndroidOptionsHonor) *PushTaskNotificationAndroidOptions {
	s.Honor = v
	return s
}

func (s *PushTaskNotificationAndroidOptions) SetHuawei(v *PushTaskNotificationAndroidOptionsHuawei) *PushTaskNotificationAndroidOptions {
	s.Huawei = v
	return s
}

func (s *PushTaskNotificationAndroidOptions) SetOppo(v *PushTaskNotificationAndroidOptionsOppo) *PushTaskNotificationAndroidOptions {
	s.Oppo = v
	return s
}

func (s *PushTaskNotificationAndroidOptions) Validate() error {
	if s.Accs != nil {
		if err := s.Accs.Validate(); err != nil {
			return err
		}
	}
	if s.Honor != nil {
		if err := s.Honor.Validate(); err != nil {
			return err
		}
	}
	if s.Huawei != nil {
		if err := s.Huawei.Validate(); err != nil {
			return err
		}
	}
	if s.Oppo != nil {
		if err := s.Oppo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PushTaskNotificationAndroidOptionsAccs struct {
	// 客户端 SDK 本地注册的自定义通知栏布局编号。
	//
	// example:
	//
	// 1
	CustomStyle *int32 `json:"CustomStyle,omitempty" xml:"CustomStyle,omitempty"`
	// 通知到达时的设备提醒方式：VIBRATE（震动）、SOUND（铃声）、BOTH（震动加铃声）、NONE（静音）。
	//
	// example:
	//
	// BOTH
	NotifyType *string `json:"NotifyType,omitempty" xml:"NotifyType,omitempty"`
	// 当 OpenType 为 ACTIVITY 时拉起的客户端完整 Activity 类名。
	//
	// example:
	//
	// com.example.app.DetailActivity
	OpenActivity *string `json:"OpenActivity,omitempty" xml:"OpenActivity,omitempty"`
	// 点击通知后的打开方式：APPLICATION（打开应用）、ACTIVITY（打开页面）、URL（打开链接）、NONE（无动作）。
	//
	// example:
	//
	// APPLICATION
	OpenType *string `json:"OpenType,omitempty" xml:"OpenType,omitempty"`
	// 当 OpenType 为 URL 时跳转的 HTTP 或 HTTPS 网页地址。
	//
	// example:
	//
	// https://example.com/detail
	OpenUrl *string `json:"OpenUrl,omitempty" xml:"OpenUrl,omitempty"`
	// Android 通知优先级，取值范围 -2 至 2。
	//
	// example:
	//
	// 0
	Priority *int32 `json:"Priority,omitempty" xml:"Priority,omitempty"`
	// 客户端通知按会话聚合分组的标识。
	//
	// example:
	//
	// thread_1001
	ThreadId *string `json:"ThreadId,omitempty" xml:"ThreadId,omitempty"`
}

func (s PushTaskNotificationAndroidOptionsAccs) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationAndroidOptionsAccs) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetCustomStyle() *int32 {
	return s.CustomStyle
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetNotifyType() *string {
	return s.NotifyType
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetOpenActivity() *string {
	return s.OpenActivity
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetOpenType() *string {
	return s.OpenType
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetOpenUrl() *string {
	return s.OpenUrl
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetPriority() *int32 {
	return s.Priority
}

func (s *PushTaskNotificationAndroidOptionsAccs) GetThreadId() *string {
	return s.ThreadId
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetCustomStyle(v int32) *PushTaskNotificationAndroidOptionsAccs {
	s.CustomStyle = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetNotifyType(v string) *PushTaskNotificationAndroidOptionsAccs {
	s.NotifyType = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetOpenActivity(v string) *PushTaskNotificationAndroidOptionsAccs {
	s.OpenActivity = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetOpenType(v string) *PushTaskNotificationAndroidOptionsAccs {
	s.OpenType = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetOpenUrl(v string) *PushTaskNotificationAndroidOptionsAccs {
	s.OpenUrl = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetPriority(v int32) *PushTaskNotificationAndroidOptionsAccs {
	s.Priority = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) SetThreadId(v string) *PushTaskNotificationAndroidOptionsAccs {
	s.ThreadId = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsAccs) Validate() error {
	return dara.Validate(s)
}

type PushTaskNotificationAndroidOptionsHonor struct {
	// 荣耀通知重要度分类：0（资讯营销类）、1（服务与通讯类）。
	//
	// example:
	//
	// 1
	Importance *int32 `json:"Importance,omitempty" xml:"Importance,omitempty"`
}

func (s PushTaskNotificationAndroidOptionsHonor) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationAndroidOptionsHonor) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationAndroidOptionsHonor) GetImportance() *int32 {
	return s.Importance
}

func (s *PushTaskNotificationAndroidOptionsHonor) SetImportance(v int32) *PushTaskNotificationAndroidOptionsHonor {
	s.Importance = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHonor) Validate() error {
	return dara.Validate(s)
}

type PushTaskNotificationAndroidOptionsHuawei struct {
	// 华为通知业务形态：0（普通通知消息）、1（实况窗消息）。
	//
	// example:
	//
	// 0
	BusinessType *int32 `json:"BusinessType,omitempty" xml:"BusinessType,omitempty"`
	// 华为推送特殊权益消息自分类标识，如 IM、VOIP、TRAVEL 等。
	//
	// example:
	//
	// IM
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// 华为消息分类级别：0（资讯营销类）、1（服务与通讯类）。
	//
	// example:
	//
	// 1
	Importance *int32 `json:"Importance,omitempty" xml:"Importance,omitempty"`
	// 华为实况窗通知原始 JSON 字符串负载。
	//
	// example:
	//
	// {"event":"DELIVERY","status":1}
	LiveNotificationPayload *string `json:"LiveNotificationPayload,omitempty" xml:"LiveNotificationPayload,omitempty"`
	// 华为推送控制台配置的下行消息回执项目 ID。
	//
	// example:
	//
	// hw_receipt_01
	ReceiptId *string `json:"ReceiptId,omitempty" xml:"ReceiptId,omitempty"`
	// 华为通道投递紧急度级别，支持 HIGH 与 NORMAL。
	//
	// example:
	//
	// NORMAL
	Urgency *string `json:"Urgency,omitempty" xml:"Urgency,omitempty"`
}

func (s PushTaskNotificationAndroidOptionsHuawei) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationAndroidOptionsHuawei) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationAndroidOptionsHuawei) GetBusinessType() *int32 {
	return s.BusinessType
}

func (s *PushTaskNotificationAndroidOptionsHuawei) GetCategory() *string {
	return s.Category
}

func (s *PushTaskNotificationAndroidOptionsHuawei) GetImportance() *int32 {
	return s.Importance
}

func (s *PushTaskNotificationAndroidOptionsHuawei) GetLiveNotificationPayload() *string {
	return s.LiveNotificationPayload
}

func (s *PushTaskNotificationAndroidOptionsHuawei) GetReceiptId() *string {
	return s.ReceiptId
}

func (s *PushTaskNotificationAndroidOptionsHuawei) GetUrgency() *string {
	return s.Urgency
}

func (s *PushTaskNotificationAndroidOptionsHuawei) SetBusinessType(v int32) *PushTaskNotificationAndroidOptionsHuawei {
	s.BusinessType = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHuawei) SetCategory(v string) *PushTaskNotificationAndroidOptionsHuawei {
	s.Category = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHuawei) SetImportance(v int32) *PushTaskNotificationAndroidOptionsHuawei {
	s.Importance = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHuawei) SetLiveNotificationPayload(v string) *PushTaskNotificationAndroidOptionsHuawei {
	s.LiveNotificationPayload = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHuawei) SetReceiptId(v string) *PushTaskNotificationAndroidOptionsHuawei {
	s.ReceiptId = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHuawei) SetUrgency(v string) *PushTaskNotificationAndroidOptionsHuawei {
	s.Urgency = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsHuawei) Validate() error {
	return dara.Validate(s)
}

type PushTaskNotificationAndroidOptionsOppo struct {
	// OPPO 通道消息分类标识，如 IM、ACCOUNT、ORDER、CONTENT 等。
	//
	// example:
	//
	// IM
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// 移除或结束 OPPO 流体云卡片展示的数据 JSON 字符串。
	//
	// example:
	//
	// {"orderId":"202612010001"}
	DeleteIntentData *string `json:"DeleteIntentData,omitempty" xml:"DeleteIntentData,omitempty"`
	// OPPO 流体云智能服务意图配置 JSON 字符串。
	//
	// example:
	//
	// {"intent":"ORDER_STATUS"}
	IntelligentIntent *string `json:"IntelligentIntent,omitempty" xml:"IntelligentIntent,omitempty"`
	// OPPO 通知提醒方式等级：1（通知栏）、2（通知栏与锁屏）、16（横幅震动铃声强提醒）。
	//
	// example:
	//
	// 2
	NotifyLevel *int64 `json:"NotifyLevel,omitempty" xml:"NotifyLevel,omitempty"`
	// OPPO 私信模板正文变量替换 JSON 对象字符串。
	//
	// example:
	//
	// {"contentVar":"包裹已派送"}
	PrivateContentParameters *string `json:"PrivateContentParameters,omitempty" xml:"PrivateContentParameters,omitempty"`
	// OPPO 开放平台申请通过的私信模板 ID。
	//
	// example:
	//
	// oppo_tpl_1001
	PrivateMsgTemplateId *string `json:"PrivateMsgTemplateId,omitempty" xml:"PrivateMsgTemplateId,omitempty"`
	// OPPO 私信模板标题变量替换 JSON 对象字符串。
	//
	// example:
	//
	// {"titleVar":"提醒"}
	PrivateTitleParameters *string `json:"PrivateTitleParameters,omitempty" xml:"PrivateTitleParameters,omitempty"`
}

func (s PushTaskNotificationAndroidOptionsOppo) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationAndroidOptionsOppo) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetCategory() *string {
	return s.Category
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetDeleteIntentData() *string {
	return s.DeleteIntentData
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetIntelligentIntent() *string {
	return s.IntelligentIntent
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetNotifyLevel() *int64 {
	return s.NotifyLevel
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetPrivateContentParameters() *string {
	return s.PrivateContentParameters
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetPrivateMsgTemplateId() *string {
	return s.PrivateMsgTemplateId
}

func (s *PushTaskNotificationAndroidOptionsOppo) GetPrivateTitleParameters() *string {
	return s.PrivateTitleParameters
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetCategory(v string) *PushTaskNotificationAndroidOptionsOppo {
	s.Category = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetDeleteIntentData(v string) *PushTaskNotificationAndroidOptionsOppo {
	s.DeleteIntentData = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetIntelligentIntent(v string) *PushTaskNotificationAndroidOptionsOppo {
	s.IntelligentIntent = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetNotifyLevel(v int64) *PushTaskNotificationAndroidOptionsOppo {
	s.NotifyLevel = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetPrivateContentParameters(v string) *PushTaskNotificationAndroidOptionsOppo {
	s.PrivateContentParameters = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetPrivateMsgTemplateId(v string) *PushTaskNotificationAndroidOptionsOppo {
	s.PrivateMsgTemplateId = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) SetPrivateTitleParameters(v string) *PushTaskNotificationAndroidOptionsOppo {
	s.PrivateTitleParameters = &v
	return s
}

func (s *PushTaskNotificationAndroidOptionsOppo) Validate() error {
	return dara.Validate(s)
}

type PushTaskNotificationIos struct {
	// iOS 推送目标环境，支持 PRODUCT（生产环境）与 DEV（沙箱开发环境）。
	//
	// example:
	//
	// PRODUCT
	ApnsEnv *string `json:"ApnsEnv,omitempty" xml:"ApnsEnv,omitempty"`
	// 设置 iOS 应用图标右上角显示的固定角标数值，0 表示清除角标。
	//
	// example:
	//
	// 1
	Badge *int32 `json:"Badge,omitempty" xml:"Badge,omitempty"`
	// 是否由服务端自动对该设备的角标计数加 1。
	BadgeAutoIncrement *bool `json:"BadgeAutoIncrement,omitempty" xml:"BadgeAutoIncrement,omitempty"`
	// 关联客户端注册的 UNNotificationCategory 标识，用于展示快捷交互按钮。
	//
	// example:
	//
	// ORDER_CATEGORY
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// 对应 APNs apns-collapse-id 请求头，相同标识的新通知会替换通知栏中的旧通知。
	//
	// example:
	//
	// collapse_order_1001
	CollapseId *string `json:"CollapseId,omitempty" xml:"CollapseId,omitempty"`
	// 随 APNs 载荷下发给客户端的自定义键值对，格式为 JSON 对象字符串。
	//
	// example:
	//
	// {"route":"/order/1001"}
	ExtParameters *string `json:"ExtParameters,omitempty" xml:"ExtParameters,omitempty"`
	// iOS 15 及以上通知中断级别，支持 passive、active、time-sensitive、critical。
	//
	// example:
	//
	// active
	InterruptionLevel *string `json:"InterruptionLevel,omitempty" xml:"InterruptionLevel,omitempty"`
	// iOS 锁屏与灵动岛实时活动（Live Activity）推送配置。
	LiveActivity *PushTaskNotificationIosLiveActivity `json:"LiveActivity,omitempty" xml:"LiveActivity,omitempty" type:"Struct"`
	// iOS 通知到达时播放的提示音文件名，默认系统提示音填 default。
	//
	// example:
	//
	// default
	Music *string `json:"Music,omitempty" xml:"Music,omitempty"`
	// 是否开启 Notification Service Extension（mutable-content=1）以支持客户端富媒体处理。
	Mutable *bool `json:"Mutable,omitempty" xml:"Mutable,omitempty"`
	// iOS 15 及以上通知摘要排序权重评分，取值范围 0.0 至 1.0。
	//
	// example:
	//
	// 0.8
	RelevanceScore *float64 `json:"RelevanceScore,omitempty" xml:"RelevanceScore,omitempty"`
	// 是否发送 APNs 静默后台通知（content-available=1）。
	Silent *bool `json:"Silent,omitempty" xml:"Silent,omitempty"`
	// iOS 通知栏标题下方展示的副标题文本。
	//
	// example:
	//
	// 物流动态
	Subtitle *string `json:"Subtitle,omitempty" xml:"Subtitle,omitempty"`
	// iOS 通知中心按会话聚合分组展示的 thread-id。
	//
	// example:
	//
	// thread_chat_1001
	ThreadId *string `json:"ThreadId,omitempty" xml:"ThreadId,omitempty"`
}

func (s PushTaskNotificationIos) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationIos) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationIos) GetApnsEnv() *string {
	return s.ApnsEnv
}

func (s *PushTaskNotificationIos) GetBadge() *int32 {
	return s.Badge
}

func (s *PushTaskNotificationIos) GetBadgeAutoIncrement() *bool {
	return s.BadgeAutoIncrement
}

func (s *PushTaskNotificationIos) GetCategory() *string {
	return s.Category
}

func (s *PushTaskNotificationIos) GetCollapseId() *string {
	return s.CollapseId
}

func (s *PushTaskNotificationIos) GetExtParameters() *string {
	return s.ExtParameters
}

func (s *PushTaskNotificationIos) GetInterruptionLevel() *string {
	return s.InterruptionLevel
}

func (s *PushTaskNotificationIos) GetLiveActivity() *PushTaskNotificationIosLiveActivity {
	return s.LiveActivity
}

func (s *PushTaskNotificationIos) GetMusic() *string {
	return s.Music
}

func (s *PushTaskNotificationIos) GetMutable() *bool {
	return s.Mutable
}

func (s *PushTaskNotificationIos) GetRelevanceScore() *float64 {
	return s.RelevanceScore
}

func (s *PushTaskNotificationIos) GetSilent() *bool {
	return s.Silent
}

func (s *PushTaskNotificationIos) GetSubtitle() *string {
	return s.Subtitle
}

func (s *PushTaskNotificationIos) GetThreadId() *string {
	return s.ThreadId
}

func (s *PushTaskNotificationIos) SetApnsEnv(v string) *PushTaskNotificationIos {
	s.ApnsEnv = &v
	return s
}

func (s *PushTaskNotificationIos) SetBadge(v int32) *PushTaskNotificationIos {
	s.Badge = &v
	return s
}

func (s *PushTaskNotificationIos) SetBadgeAutoIncrement(v bool) *PushTaskNotificationIos {
	s.BadgeAutoIncrement = &v
	return s
}

func (s *PushTaskNotificationIos) SetCategory(v string) *PushTaskNotificationIos {
	s.Category = &v
	return s
}

func (s *PushTaskNotificationIos) SetCollapseId(v string) *PushTaskNotificationIos {
	s.CollapseId = &v
	return s
}

func (s *PushTaskNotificationIos) SetExtParameters(v string) *PushTaskNotificationIos {
	s.ExtParameters = &v
	return s
}

func (s *PushTaskNotificationIos) SetInterruptionLevel(v string) *PushTaskNotificationIos {
	s.InterruptionLevel = &v
	return s
}

func (s *PushTaskNotificationIos) SetLiveActivity(v *PushTaskNotificationIosLiveActivity) *PushTaskNotificationIos {
	s.LiveActivity = v
	return s
}

func (s *PushTaskNotificationIos) SetMusic(v string) *PushTaskNotificationIos {
	s.Music = &v
	return s
}

func (s *PushTaskNotificationIos) SetMutable(v bool) *PushTaskNotificationIos {
	s.Mutable = &v
	return s
}

func (s *PushTaskNotificationIos) SetRelevanceScore(v float64) *PushTaskNotificationIos {
	s.RelevanceScore = &v
	return s
}

func (s *PushTaskNotificationIos) SetSilent(v bool) *PushTaskNotificationIos {
	s.Silent = &v
	return s
}

func (s *PushTaskNotificationIos) SetSubtitle(v string) *PushTaskNotificationIos {
	s.Subtitle = &v
	return s
}

func (s *PushTaskNotificationIos) SetThreadId(v string) *PushTaskNotificationIos {
	s.ThreadId = &v
	return s
}

func (s *PushTaskNotificationIos) Validate() error {
	if s.LiveActivity != nil {
		if err := s.LiveActivity.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type PushTaskNotificationIosLiveActivity struct {
	// 创建实时活动（start）时传入的静态属性 JSON 对象字符串。
	//
	// example:
	//
	// {"merchantName":"EMAS Store"}
	Attributes *string `json:"Attributes,omitempty" xml:"Attributes,omitempty"`
	// 客户端定义的 ActivityAttributes 结构体名称，创建实时活动（start）时使用。
	//
	// example:
	//
	// OrderDeliveryAttributes
	AttributesType *string `json:"AttributesType,omitempty" xml:"AttributesType,omitempty"`
	// 更新或结束实时活动时的动态状态（content-state）JSON 对象字符串。
	//
	// example:
	//
	// {"status":"DELIVERING","etaMinutes":15}
	ContentState *string `json:"ContentState,omitempty" xml:"ContentState,omitempty"`
	// 结束实时活动后从锁屏界面自动移除的 Unix 秒级时间戳。
	//
	// example:
	//
	// 1796198400
	DismissalDate *int64 `json:"DismissalDate,omitempty" xml:"DismissalDate,omitempty"`
	// 实时活动生命周期事件类型，支持 start（创建）、update（更新）、end（结束）。
	//
	// example:
	//
	// update
	Event *string `json:"Event,omitempty" xml:"Event,omitempty"`
	// 标识单个实时活动实例的业务唯一 ID。
	//
	// example:
	//
	// la_order_1001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// 标记当前实时活动状态已陈旧的 Unix 秒级时间戳。
	//
	// example:
	//
	// 1796194800
	StaleDate *int64 `json:"StaleDate,omitempty" xml:"StaleDate,omitempty"`
}

func (s PushTaskNotificationIosLiveActivity) String() string {
	return dara.Prettify(s)
}

func (s PushTaskNotificationIosLiveActivity) GoString() string {
	return s.String()
}

func (s *PushTaskNotificationIosLiveActivity) GetAttributes() *string {
	return s.Attributes
}

func (s *PushTaskNotificationIosLiveActivity) GetAttributesType() *string {
	return s.AttributesType
}

func (s *PushTaskNotificationIosLiveActivity) GetContentState() *string {
	return s.ContentState
}

func (s *PushTaskNotificationIosLiveActivity) GetDismissalDate() *int64 {
	return s.DismissalDate
}

func (s *PushTaskNotificationIosLiveActivity) GetEvent() *string {
	return s.Event
}

func (s *PushTaskNotificationIosLiveActivity) GetId() *string {
	return s.Id
}

func (s *PushTaskNotificationIosLiveActivity) GetStaleDate() *int64 {
	return s.StaleDate
}

func (s *PushTaskNotificationIosLiveActivity) SetAttributes(v string) *PushTaskNotificationIosLiveActivity {
	s.Attributes = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) SetAttributesType(v string) *PushTaskNotificationIosLiveActivity {
	s.AttributesType = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) SetContentState(v string) *PushTaskNotificationIosLiveActivity {
	s.ContentState = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) SetDismissalDate(v int64) *PushTaskNotificationIosLiveActivity {
	s.DismissalDate = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) SetEvent(v string) *PushTaskNotificationIosLiveActivity {
	s.Event = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) SetId(v string) *PushTaskNotificationIosLiveActivity {
	s.Id = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) SetStaleDate(v int64) *PushTaskNotificationIosLiveActivity {
	s.StaleDate = &v
	return s
}

func (s *PushTaskNotificationIosLiveActivity) Validate() error {
	return dara.Validate(s)
}

type PushTaskOptions struct {
	// 推送任务与离线缓存消息的绝对过期时间，支持 UTC ISO-8601 时间格式或毫秒时间戳字符串。
	//
	// example:
	//
	// 2026-12-04T12:00:00Z
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// 调用方自定义的业务任务批次追踪标识。
	//
	// example:
	//
	// promo_20261201_01
	JobKey *string `json:"JobKey,omitempty" xml:"JobKey,omitempty"`
	// 可选的自定义正整数消息标识，未指定时由服务端自动生成。
	//
	// example:
	//
	// 500001
	MessageId *int64 `json:"MessageId,omitempty" xml:"MessageId,omitempty"`
	// 定时推送任务的计划触发时间，支持 UTC ISO-8601 时间格式或毫秒时间戳字符串。
	//
	// example:
	//
	// 2026-12-01T12:00:00Z
	PushTime *string `json:"PushTime,omitempty" xml:"PushTime,omitempty"`
	// 当通知内容超出厂商或 APNs 字节上限时是否自动截断正文。
	Trim *bool `json:"Trim,omitempty" xml:"Trim,omitempty"`
	// 限定允许使用的推送通道，多个通道以英文逗号分隔，如 FCM,HUAWEI,APNS,LINK。
	//
	// example:
	//
	// FCM,HUAWEI,LINK
	UseChannels *string `json:"UseChannels,omitempty" xml:"UseChannels,omitempty"`
}

func (s PushTaskOptions) String() string {
	return dara.Prettify(s)
}

func (s PushTaskOptions) GoString() string {
	return s.String()
}

func (s *PushTaskOptions) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *PushTaskOptions) GetJobKey() *string {
	return s.JobKey
}

func (s *PushTaskOptions) GetMessageId() *int64 {
	return s.MessageId
}

func (s *PushTaskOptions) GetPushTime() *string {
	return s.PushTime
}

func (s *PushTaskOptions) GetTrim() *bool {
	return s.Trim
}

func (s *PushTaskOptions) GetUseChannels() *string {
	return s.UseChannels
}

func (s *PushTaskOptions) SetExpireTime(v string) *PushTaskOptions {
	s.ExpireTime = &v
	return s
}

func (s *PushTaskOptions) SetJobKey(v string) *PushTaskOptions {
	s.JobKey = &v
	return s
}

func (s *PushTaskOptions) SetMessageId(v int64) *PushTaskOptions {
	s.MessageId = &v
	return s
}

func (s *PushTaskOptions) SetPushTime(v string) *PushTaskOptions {
	s.PushTime = &v
	return s
}

func (s *PushTaskOptions) SetTrim(v bool) *PushTaskOptions {
	s.Trim = &v
	return s
}

func (s *PushTaskOptions) SetUseChannels(v string) *PushTaskOptions {
	s.UseChannels = &v
	return s
}

func (s *PushTaskOptions) Validate() error {
	return dara.Validate(s)
}

type PushTaskTarget struct {
	// 目标设备的操作系统平台，支持 ANDROID、IOS、ALL。
	//
	// example:
	//
	// ALL
	Platform *string `json:"Platform,omitempty" xml:"Platform,omitempty"`
	// 目标维度类型，支持 DEVICE（按设备）、ACCOUNT（按账号）、TAG（按标签）、ALL（全量设备）、FILE（按上传文件，当前支持 DEVICE,<fileKey>）等。
	//
	// example:
	//
	// DEVICE
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// 目标匹配值。DEVICE 或 ACCOUNT 时为英文逗号分隔标识列表；TAG 时为标签条件；FILE 时为 DEVICE,<fileKey>；ALL 时可留空。
	//
	// example:
	//
	// e2b19f0842094578a123456789abcdef
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s PushTaskTarget) String() string {
	return dara.Prettify(s)
}

func (s PushTaskTarget) GoString() string {
	return s.String()
}

func (s *PushTaskTarget) GetPlatform() *string {
	return s.Platform
}

func (s *PushTaskTarget) GetType() *string {
	return s.Type
}

func (s *PushTaskTarget) GetValue() *string {
	return s.Value
}

func (s *PushTaskTarget) SetPlatform(v string) *PushTaskTarget {
	s.Platform = &v
	return s
}

func (s *PushTaskTarget) SetType(v string) *PushTaskTarget {
	s.Type = &v
	return s
}

func (s *PushTaskTarget) SetValue(v string) *PushTaskTarget {
	s.Value = &v
	return s
}

func (s *PushTaskTarget) Validate() error {
	return dara.Validate(s)
}
