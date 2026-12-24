// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictQualityIssue interface {
	dara.Model
	String() string
	GoString() string
	SetCandidateRef(v string) *AlertTargetConflictQualityIssue
	GetCandidateRef() *string
	SetFieldRef(v string) *AlertTargetConflictQualityIssue
	GetFieldRef() *string
	SetIdentifier(v string) *AlertTargetConflictQualityIssue
	GetIdentifier() *string
	SetIssueCode(v string) *AlertTargetConflictQualityIssue
	GetIssueCode() *string
	SetIssueKey(v string) *AlertTargetConflictQualityIssue
	GetIssueKey() *string
	SetMessage(v string) *AlertTargetConflictQualityIssue
	GetMessage() *string
	SetName(v string) *AlertTargetConflictQualityIssue
	GetName() *string
	SetObjectKey(v string) *AlertTargetConflictQualityIssue
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictQualityIssue
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictQualityIssue
	GetObservedAt() *string
	SetOriginKind(v string) *AlertTargetConflictQualityIssue
	GetOriginKind() *string
	SetSource(v string) *AlertTargetConflictQualityIssue
	GetSource() *string
}

type AlertTargetConflictQualityIssue struct {
	// 发生配置质量问题的安全候选引用。
	CandidateRef *string `json:"candidateRef,omitempty" xml:"candidateRef,omitempty"`
	// 关联字段的安全不透明引用，可为空。
	FieldRef *string `json:"fieldRef,omitempty" xml:"fieldRef,omitempty"`
	// 新检测原样保存并返回业务标识，不脱敏。
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// 安全配置质量规则码，不包含原始配置或解析异常。
	IssueCode *string `json:"issueCode,omitempty" xml:"issueCode,omitempty"`
	// 绑定当前版本的不透明质量提示键。
	IssueKey *string `json:"issueKey,omitempty" xml:"issueKey,omitempty"`
	// 安全通用说明，不包含 URL、动态敏感键、凭证或原始配置。
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// 新检测原样保存并返回对象名称，不脱敏；按纯文本展示。
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// 关联目标身份的不透明键，不证明本对象同时有内容冲突。
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// CONTACT、CONTACT_GROUP、ALERT_ROBOT 或 WEBHOOK。
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// ISO 8601 格式，包含时区；生成本提示的完整观察时间。
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// 区分独立对象和联系人派生产物的安全原点类型。
	OriginKind *string `json:"originKind,omitempty" xml:"originKind,omitempty"`
	// 本轮读取的 CMS/ARMS 来源或其派生产物；不驱动 OBS-only 质量扫描。
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s AlertTargetConflictQualityIssue) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictQualityIssue) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictQualityIssue) GetCandidateRef() *string {
	return s.CandidateRef
}

func (s *AlertTargetConflictQualityIssue) GetFieldRef() *string {
	return s.FieldRef
}

func (s *AlertTargetConflictQualityIssue) GetIdentifier() *string {
	return s.Identifier
}

func (s *AlertTargetConflictQualityIssue) GetIssueCode() *string {
	return s.IssueCode
}

func (s *AlertTargetConflictQualityIssue) GetIssueKey() *string {
	return s.IssueKey
}

func (s *AlertTargetConflictQualityIssue) GetMessage() *string {
	return s.Message
}

func (s *AlertTargetConflictQualityIssue) GetName() *string {
	return s.Name
}

func (s *AlertTargetConflictQualityIssue) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictQualityIssue) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictQualityIssue) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictQualityIssue) GetOriginKind() *string {
	return s.OriginKind
}

func (s *AlertTargetConflictQualityIssue) GetSource() *string {
	return s.Source
}

func (s *AlertTargetConflictQualityIssue) SetCandidateRef(v string) *AlertTargetConflictQualityIssue {
	s.CandidateRef = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetFieldRef(v string) *AlertTargetConflictQualityIssue {
	s.FieldRef = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetIdentifier(v string) *AlertTargetConflictQualityIssue {
	s.Identifier = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetIssueCode(v string) *AlertTargetConflictQualityIssue {
	s.IssueCode = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetIssueKey(v string) *AlertTargetConflictQualityIssue {
	s.IssueKey = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetMessage(v string) *AlertTargetConflictQualityIssue {
	s.Message = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetName(v string) *AlertTargetConflictQualityIssue {
	s.Name = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetObjectKey(v string) *AlertTargetConflictQualityIssue {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetObjectType(v string) *AlertTargetConflictQualityIssue {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetObservedAt(v string) *AlertTargetConflictQualityIssue {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetOriginKind(v string) *AlertTargetConflictQualityIssue {
	s.OriginKind = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) SetSource(v string) *AlertTargetConflictQualityIssue {
	s.Source = &v
	return s
}

func (s *AlertTargetConflictQualityIssue) Validate() error {
	return dara.Validate(s)
}
