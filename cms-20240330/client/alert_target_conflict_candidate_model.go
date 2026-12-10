// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictCandidate interface {
	dara.Model
	String() string
	GoString() string
	SetCandidateRef(v string) *AlertTargetConflictCandidate
	GetCandidateRef() *string
	SetGmtModified(v string) *AlertTargetConflictCandidate
	GetGmtModified() *string
	SetIdentifier(v string) *AlertTargetConflictCandidate
	GetIdentifier() *string
	SetName(v string) *AlertTargetConflictCandidate
	GetName() *string
	SetObservedAt(v string) *AlertTargetConflictCandidate
	GetObservedAt() *string
	SetOriginKind(v string) *AlertTargetConflictCandidate
	GetOriginKind() *string
	SetOrigins(v []*AlertTargetConflictOrigin) *AlertTargetConflictCandidate
	GetOrigins() []*AlertTargetConflictOrigin
	SetSource(v string) *AlertTargetConflictCandidate
	GetSource() *string
}

type AlertTargetConflictCandidate struct {
	// 绑定当前结果版本和 ObjectKey 的不透明引用，不是长期业务 ID 或授权凭据。
	CandidateRef *string `json:"candidateRef,omitempty" xml:"candidateRef,omitempty"`
	// ISO 8601 格式，包含时区；按实际数据库时区和精度解释，不是 DTS 追平时间，可为空。
	GmtModified *string `json:"gmtModified,omitempty" xml:"gmtModified,omitempty"`
	// 新检测原样保存并返回本候选的原标识变体，不脱敏，不用于替代不透明 ObjectKey。
	Identifier *string `json:"identifier,omitempty" xml:"identifier,omitempty"`
	// 新检测原样保存并返回候选名称，不脱敏；按纯文本展示，不执行其中的 HTML。
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// ISO 8601 格式，包含时区；本次检测最后完整观察该候选的时间。
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// 例如 DIRECT_WEBHOOK、CONTACT_CALLBACK；区分独立对象与联系人派生产物。
	OriginKind *string `json:"originKind,omitempty" xml:"originKind,omitempty"`
	// 等价候选可以保留多个原点；新检测的原点业务标识与名称原样保存并返回，不脱敏，不返回物理行 ID。
	Origins []*AlertTargetConflictOrigin `json:"origins,omitempty" xml:"origins,omitempty" type:"Repeated"`
	// CMS、ARMS 或 OBS；是结果元数据，不是可选择检测范围的客户入参。
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
}

func (s AlertTargetConflictCandidate) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictCandidate) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictCandidate) GetCandidateRef() *string {
	return s.CandidateRef
}

func (s *AlertTargetConflictCandidate) GetGmtModified() *string {
	return s.GmtModified
}

func (s *AlertTargetConflictCandidate) GetIdentifier() *string {
	return s.Identifier
}

func (s *AlertTargetConflictCandidate) GetName() *string {
	return s.Name
}

func (s *AlertTargetConflictCandidate) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictCandidate) GetOriginKind() *string {
	return s.OriginKind
}

func (s *AlertTargetConflictCandidate) GetOrigins() []*AlertTargetConflictOrigin {
	return s.Origins
}

func (s *AlertTargetConflictCandidate) GetSource() *string {
	return s.Source
}

func (s *AlertTargetConflictCandidate) SetCandidateRef(v string) *AlertTargetConflictCandidate {
	s.CandidateRef = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetGmtModified(v string) *AlertTargetConflictCandidate {
	s.GmtModified = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetIdentifier(v string) *AlertTargetConflictCandidate {
	s.Identifier = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetName(v string) *AlertTargetConflictCandidate {
	s.Name = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetObservedAt(v string) *AlertTargetConflictCandidate {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetOriginKind(v string) *AlertTargetConflictCandidate {
	s.OriginKind = &v
	return s
}

func (s *AlertTargetConflictCandidate) SetOrigins(v []*AlertTargetConflictOrigin) *AlertTargetConflictCandidate {
	s.Origins = v
	return s
}

func (s *AlertTargetConflictCandidate) SetSource(v string) *AlertTargetConflictCandidate {
	s.Source = &v
	return s
}

func (s *AlertTargetConflictCandidate) Validate() error {
	if s.Origins != nil {
		for _, item := range s.Origins {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
