// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAlertTargetConflictDetail interface {
	dara.Model
	String() string
	GoString() string
	SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictDetail
	GetCandidates() []*AlertTargetConflictCandidate
	SetConflictKinds(v []*string) *AlertTargetConflictDetail
	GetConflictKinds() []*string
	SetConflictSources(v []*string) *AlertTargetConflictDetail
	GetConflictSources() []*string
	SetDifferenceFields(v []*string) *AlertTargetConflictDetail
	GetDifferenceFields() []*string
	SetFieldRows(v []*AlertTargetConflictFieldRow) *AlertTargetConflictDetail
	GetFieldRows() []*AlertTargetConflictFieldRow
	SetObjectKey(v string) *AlertTargetConflictDetail
	GetObjectKey() *string
	SetObjectType(v string) *AlertTargetConflictDetail
	GetObjectType() *string
	SetObservedAt(v string) *AlertTargetConflictDetail
	GetObservedAt() *string
	SetPairs(v []*AlertTargetConflictPair) *AlertTargetConflictDetail
	GetPairs() []*AlertTargetConflictPair
	SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictDetail
	GetPrediction() *AlertTargetConflictPrediction
	SetView(v string) *AlertTargetConflictDetail
	GetView() *string
}

type AlertTargetConflictDetail struct {
	// 所有检测时保存的候选；新检测的业务标识与名称原样返回，不脱敏，保留同源多值与原点。
	Candidates []*AlertTargetConflictCandidate `json:"candidates,omitempty" xml:"candidates,omitempty" type:"Repeated"`
	// 来源间、来源与目标、同源候选差异的非互斥标签。
	ConflictKinds []*string `json:"conflictKinds,omitempty" xml:"conflictKinds,omitempty" type:"Repeated"`
	// 参与冲突的 CMS、ARMS、OBS 来源标签。
	ConflictSources []*string `json:"conflictSources,omitempty" xml:"conflictSources,omitempty" type:"Repeated"`
	// 检测时保存的差异字段名或路径；新检测保留动态键原文，不脱敏。
	DifferenceFields []*string `json:"differenceFields,omitempty" xml:"differenceFields,omitempty" type:"Repeated"`
	// 本次详情页的字段行；新检测的字段值与路径不脱敏，保留原值及类型；页大小及游标在响应顶层 MaxResults、NextToken，TotalCount 是所选比较对和视图的字段行总数。
	FieldRows []*AlertTargetConflictFieldRow `json:"fieldRows,omitempty" xml:"fieldRows,omitempty" type:"Repeated"`
	// 当前成功结果中的稳定不透明目标身份键。
	ObjectKey *string `json:"objectKey,omitempty" xml:"objectKey,omitempty"`
	// CONTACT、CONTACT_GROUP、ALERT_ROBOT 或 WEBHOOK。
	ObjectType *string `json:"objectType,omitempty" xml:"objectType,omitempty"`
	// ISO 8601 格式，包含时区；本身份最后完整观察时间，不是当前配置时间。
	ObservedAt *string `json:"observedAt,omitempty" xml:"observedAt,omitempty"`
	// 通过 Pair 或左右 CandidateRef 选择已保存比较对，不能选择其他对象或版本中的引用。
	Pairs []*AlertTargetConflictPair `json:"pairs,omitempty" xml:"pairs,omitempty" type:"Repeated"`
	// 检测阶段保存的预判，不在详情查询时重新计算。
	Prediction *AlertTargetConflictPrediction `json:"prediction,omitempty" xml:"prediction,omitempty"`
	// DIFFERENCES 仅差异字段；COMPARED_FIELDS 全部比较白名单字段；新检测不屏蔽这些字段中的业务值，不新增或支持 RAW 视图。
	View *string `json:"view,omitempty" xml:"view,omitempty"`
}

func (s AlertTargetConflictDetail) String() string {
	return dara.Prettify(s)
}

func (s AlertTargetConflictDetail) GoString() string {
	return s.String()
}

func (s *AlertTargetConflictDetail) GetCandidates() []*AlertTargetConflictCandidate {
	return s.Candidates
}

func (s *AlertTargetConflictDetail) GetConflictKinds() []*string {
	return s.ConflictKinds
}

func (s *AlertTargetConflictDetail) GetConflictSources() []*string {
	return s.ConflictSources
}

func (s *AlertTargetConflictDetail) GetDifferenceFields() []*string {
	return s.DifferenceFields
}

func (s *AlertTargetConflictDetail) GetFieldRows() []*AlertTargetConflictFieldRow {
	return s.FieldRows
}

func (s *AlertTargetConflictDetail) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *AlertTargetConflictDetail) GetObjectType() *string {
	return s.ObjectType
}

func (s *AlertTargetConflictDetail) GetObservedAt() *string {
	return s.ObservedAt
}

func (s *AlertTargetConflictDetail) GetPairs() []*AlertTargetConflictPair {
	return s.Pairs
}

func (s *AlertTargetConflictDetail) GetPrediction() *AlertTargetConflictPrediction {
	return s.Prediction
}

func (s *AlertTargetConflictDetail) GetView() *string {
	return s.View
}

func (s *AlertTargetConflictDetail) SetCandidates(v []*AlertTargetConflictCandidate) *AlertTargetConflictDetail {
	s.Candidates = v
	return s
}

func (s *AlertTargetConflictDetail) SetConflictKinds(v []*string) *AlertTargetConflictDetail {
	s.ConflictKinds = v
	return s
}

func (s *AlertTargetConflictDetail) SetConflictSources(v []*string) *AlertTargetConflictDetail {
	s.ConflictSources = v
	return s
}

func (s *AlertTargetConflictDetail) SetDifferenceFields(v []*string) *AlertTargetConflictDetail {
	s.DifferenceFields = v
	return s
}

func (s *AlertTargetConflictDetail) SetFieldRows(v []*AlertTargetConflictFieldRow) *AlertTargetConflictDetail {
	s.FieldRows = v
	return s
}

func (s *AlertTargetConflictDetail) SetObjectKey(v string) *AlertTargetConflictDetail {
	s.ObjectKey = &v
	return s
}

func (s *AlertTargetConflictDetail) SetObjectType(v string) *AlertTargetConflictDetail {
	s.ObjectType = &v
	return s
}

func (s *AlertTargetConflictDetail) SetObservedAt(v string) *AlertTargetConflictDetail {
	s.ObservedAt = &v
	return s
}

func (s *AlertTargetConflictDetail) SetPairs(v []*AlertTargetConflictPair) *AlertTargetConflictDetail {
	s.Pairs = v
	return s
}

func (s *AlertTargetConflictDetail) SetPrediction(v *AlertTargetConflictPrediction) *AlertTargetConflictDetail {
	s.Prediction = v
	return s
}

func (s *AlertTargetConflictDetail) SetView(v string) *AlertTargetConflictDetail {
	s.View = &v
	return s
}

func (s *AlertTargetConflictDetail) Validate() error {
	if s.Candidates != nil {
		for _, item := range s.Candidates {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.FieldRows != nil {
		for _, item := range s.FieldRows {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Pairs != nil {
		for _, item := range s.Pairs {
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
