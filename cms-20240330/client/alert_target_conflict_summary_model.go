// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictSummary interface {
	dara.Model
	String() string
	GoString() string
	SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictSummary
	GetCandidates() []*AlertTargetConflictCandidate
	SetConflictKinds(v []*string) *AlertTargetConflictSummary
	GetConflictKinds() []*string
	SetConflictSources(v []*string) *AlertTargetConflictSummary
	GetConflictSources() []*string
	SetDifferenceFields(v []*string) *AlertTargetConflictSummary
	GetDifferenceFields() []*string
	SetObjectKey(v string) *AlertTargetConflictSummary
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictSummary
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictSummary
	GetObservedAt() *string
	SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictSummary
	GetPrediction() *AlertTargetConflictPrediction
}

type AlertTargetConflictSummary struct {
	// 检测时保存的完整候选数组；新检测的业务标识与名称原样返回，不脱敏；同一来源允许多项，不用来源到单值的映射覆盖。
	Candidates []*AlertTargetConflictCandidate `json:"candidates,omitempty" xml:"candidates,omitempty" type:"Repeated"`
	// 非互斥标签：来源间、来源与目标、同源候选差异。
	ConflictKinds []*string `json:"conflictKinds,omitempty" xml:"conflictKinds,omitempty" type:"Repeated"`
	// 参与冲突的 CMS、ARMS、OBS 来源标签。
	ConflictSources []*string `json:"conflictSources,omitempty" xml:"conflictSources,omitempty" type:"Repeated"`
	// 检测时保存的差异字段名或路径；新检测保留动态键原文，不脱敏。
	DifferenceFields []*string `json:"differenceFields,omitempty" xml:"differenceFields,omitempty" type:"Repeated"`
	// 稳定不透明目标身份键；不是裸标识、内容 hash 或授权凭据。
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// CONTACT、CONTACT_GROUP、ALERT_ROBOT 或 WEBHOOK；不包含排班。
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// ISO 8601 格式，包含时区；本身份最后完整评估的观察时间。
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// 与检测一并保存的预判；未启用时 State 为 NOT_ENABLED。
	Prediction *AlertTargetConflictPrediction `json:"prediction,omitempty" xml:"prediction,omitempty"`
}

func (s AlertTargetConflictSummary) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictSummary) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictSummary) GetCandidates() []*AlertTargetConflictCandidate {
	return s.Candidates
}

func (s *AlertTargetConflictSummary) GetConflictKinds() []*string {
	return s.ConflictKinds
}

func (s *AlertTargetConflictSummary) GetConflictSources() []*string {
	return s.ConflictSources
}

func (s *AlertTargetConflictSummary) GetDifferenceFields() []*string {
	return s.DifferenceFields
}

func (s *AlertTargetConflictSummary) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictSummary) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictSummary) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictSummary) GetPrediction() *AlertTargetConflictPrediction {
	return s.Prediction
}

func (s *AlertTargetConflictSummary) SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictSummary {
	s.Candidates = v
	return s
}

func (s *AlertTargetConflictSummary) SetConflictKinds(v []*string) *AlertTargetConflictSummary {
	s.ConflictKinds = v
	return s
}

func (s *AlertTargetConflictSummary) SetConflictSources(v []*string) *AlertTargetConflictSummary {
	s.ConflictSources = v
	return s
}

func (s *AlertTargetConflictSummary) SetDifferenceFields(v []*string) *AlertTargetConflictSummary {
	s.DifferenceFields = v
	return s
}

func (s *AlertTargetConflictSummary) SetObjectKey(v string) *AlertTargetConflictSummary {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictSummary) SetObjectType(v string) *AlertTargetConflictSummary {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictSummary) SetObservedAt(v string) *AlertTargetConflictSummary {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictSummary) SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictSummary {
	s.Prediction = v
	return s
}

func (s *AlertTargetConflictSummary) Validate() error {
	if s.Candidates != nil {
		for _, item := range s.Candidates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Prediction != nil {
		if err := s.Prediction.Validate(); err != nil {
			return err
		}
	}
	return nil
}
