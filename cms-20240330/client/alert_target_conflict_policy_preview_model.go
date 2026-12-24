// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictPolicyPreview interface {
	dara.Model
	String() string
	GoString() string
	SetAction(v string) *AlertTargetConflictPolicyPreview
	GetAction() *string
	SetDesiredCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview
	GetDesiredCandidateRefs() []*string
	SetDesiredSource(v string) *AlertTargetConflictPolicyPreview
	GetDesiredSource() *string
	SetFallbackPolicy(v string) *AlertTargetConflictPolicyPreview
	GetFallbackPolicy() *string
	SetFallbackUsed(v bool) *AlertTargetConflictPolicyPreview
	GetFallbackUsed() *bool
	SetObjectKey(v string) *AlertTargetConflictPolicyPreview
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictPolicyPreview
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictPolicyPreview
	GetObservedAt() *string
	SetPreferredSource(v string) *AlertTargetConflictPolicyPreview
	GetPreferredSource() *string
	SetQualityWarning(v string) *AlertTargetConflictPolicyPreview
	GetQualityWarning() *string
	SetReason(v string) *AlertTargetConflictPolicyPreview
	GetReason() *string
	SetRetainedCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview
	GetRetainedCandidateRefs() []*string
	SetRetainedSource(v string) *AlertTargetConflictPolicyPreview
	GetRetainedSource() *string
	SetState(v string) *AlertTargetConflictPolicyPreview
	GetState() *string
}

type AlertTargetConflictPolicyPreview struct {
	// CREATE_OBS、UPDATE_OBS、KEEP_OBS、REQUIRES_REVIEW；未能确定动作时为 null。类型不可修改的已批准分支为 KEEP_OBS，并附 TYPE_IMMUTABLE_KEEP_OBS 警告。
	//
	// if can be null:
	// true
	Action *string `json:"action,omitempty" xml:"action,omitempty"`
	// 真实字符串数组，完整保留期望配置的等价候选引用，绑定当前版本同一对象；未能确定时允许 null，不字符串化、不以实际保留引用替代。
	//
	// if can be null:
	// true
	DesiredCandidateRefs []*string `json:"desiredCandidateRefs,omitempty" xml:"desiredCandidateRefs,omitempty" type:"Repeated"`
	// 可确定的期望配置来源 CMS、ARMS、OBS；用于与内容等价不写、类型约束保留 OBS 的实际结果区分，未确定时为 null。
	//
	// if can be null:
	// true
	DesiredSource *string `json:"desiredSource,omitempty" xml:"desiredSource,omitempty"`
	// 使用回退时为 KEEP_LATEST；未回退为 null，不补默认值掩盖未决。
	//
	// if can be null:
	// true
	FallbackPolicy *string `json:"fallbackPolicy,omitempty" xml:"fallbackPolicy,omitempty"`
	// 布尔值，仅完整输入确认首选来源缺失才为 true；首选存在但矛盾、解析失败或不可写不能当作缺失回退。
	FallbackUsed *bool `json:"fallbackUsed,omitempty" xml:"fallbackUsed,omitempty"`
	// 当前结果中的不透明目标身份键，与原 List/Get 的对象关联；不是裸标识、物理行 ID 或授权凭据。
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// CONTACT、CONTACT_GROUP、ALERT_ROBOT、WEBHOOK；不包含排班，同标识不同类型或 custom 为独立身份。
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// ISO 8601 格式，包含时区；本身份最后完整评估时间，切换策略不更新该时间。
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// 首选策略对应 CMS、ARMS 或 OBS；KEEP_LATEST 无单一首选或无法确定时为 null，不把 CMS 源枚举改为 CMS1.0。
	//
	// if can be null:
	// true
	PreferredSource *string `json:"preferredSource,omitempty" xml:"preferredSource,omitempty"`
	// 安全警告码，例如 CONFIG_QUALITY、TYPE_IMMUTABLE_KEEP_OBS；无警告为 null。策略可确定保留不代表质量已解决。
	//
	// if can be null:
	// true
	QualityWarning *string `json:"qualityWarning,omitempty" xml:"qualityWarning,omitempty"`
	// 后端保存的安全决策码，例如 PREFERRED_SOURCE_PRESENT、PREFERRED_SOURCE_ABSENT、CONTENT_EQUAL、DIRECT_ROBOT_PREFERRED、SAME_SOURCE_DIFFERENCE、SAME_SOURCE_TIME_AMBIGUOUS、RESULT_REDETECTION_REQUIRED。不在页面复制策略算法。
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
	// 真实字符串数组，保留所有等价原点，引用必须属于当前结果同一对象候选集。无法确定时允许 null；空数组不表示删除成功，不转为 JSON 字符串。
	//
	// if can be null:
	// true
	RetainedCandidateRefs []*string `json:"retainedCandidateRefs,omitempty" xml:"retainedCandidateRefs,omitempty" type:"Repeated"`
	// CMS、ARMS、OBS；KEEP_OBS 指向实际保持不写的 OBS。表示配置来源而非物理权威表，无法确定时为 null。
	//
	// if can be null:
	// true
	RetainedSource *string `json:"retainedSource,omitempty" xml:"retainedSource,omitempty"`
	// AVAILABLE：该条决策可准确表达；UNAVAILABLE：依据缺失或候选未决，不任选第一条；NOT_ENABLED：能力未启用。AVAILABLE 不代表整户迁移或 VERIFY 通过。
	State *string `json:"state,omitempty" xml:"state,omitempty"`
}

func (s AlertTargetConflictPolicyPreview) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictPolicyPreview) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictPolicyPreview) GetAction() *string {
	return s.Action
}

func (s *AlertTargetConflictPolicyPreview) GetDesiredCandidateRefs() []*string {
	return s.DesiredCandidateRefs
}

func (s *AlertTargetConflictPolicyPreview) GetDesiredSource() *string {
	return s.DesiredSource
}

func (s *AlertTargetConflictPolicyPreview) GetFallbackPolicy() *string {
	return s.FallbackPolicy
}

func (s *AlertTargetConflictPolicyPreview) GetFallbackUsed() *bool {
	return s.FallbackUsed
}

func (s *AlertTargetConflictPolicyPreview) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictPolicyPreview) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictPolicyPreview) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictPolicyPreview) GetPreferredSource() *string {
	return s.PreferredSource
}

func (s *AlertTargetConflictPolicyPreview) GetQualityWarning() *string {
	return s.QualityWarning
}

func (s *AlertTargetConflictPolicyPreview) GetReason() *string {
	return s.Reason
}

func (s *AlertTargetConflictPolicyPreview) GetRetainedCandidateRefs() []*string {
	return s.RetainedCandidateRefs
}

func (s *AlertTargetConflictPolicyPreview) GetRetainedSource() *string {
	return s.RetainedSource
}

func (s *AlertTargetConflictPolicyPreview) GetState() *string {
	return s.State
}

func (s *AlertTargetConflictPolicyPreview) SetAction(v string) *AlertTargetConflictPolicyPreview {
	s.Action = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetDesiredCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview {
	s.DesiredCandidateRefs = v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetDesiredSource(v string) *AlertTargetConflictPolicyPreview {
	s.DesiredSource = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetFallbackPolicy(v string) *AlertTargetConflictPolicyPreview {
	s.FallbackPolicy = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetFallbackUsed(v bool) *AlertTargetConflictPolicyPreview {
	s.FallbackUsed = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetObjectKey(v string) *AlertTargetConflictPolicyPreview {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetObjectType(v string) *AlertTargetConflictPolicyPreview {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetObservedAt(v string) *AlertTargetConflictPolicyPreview {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetPreferredSource(v string) *AlertTargetConflictPolicyPreview {
	s.PreferredSource = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetQualityWarning(v string) *AlertTargetConflictPolicyPreview {
	s.QualityWarning = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetReason(v string) *AlertTargetConflictPolicyPreview {
	s.Reason = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetRetainedCandidateRefs(v []*string) *AlertTargetConflictPolicyPreview {
	s.RetainedCandidateRefs = v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetRetainedSource(v string) *AlertTargetConflictPolicyPreview {
	s.RetainedSource = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) SetState(v string) *AlertTargetConflictPolicyPreview {
	s.State = &v
	return s
}

func (s *AlertTargetConflictPolicyPreview) Validate() error {
	return dara.Validate(s)
}
