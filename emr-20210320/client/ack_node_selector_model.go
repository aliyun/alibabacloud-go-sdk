// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAckNodeSelector interface {
	dara.Model
	String() string
	GoString() string
	SetLabels(v []*AckNodeSelectorLabels) *AckNodeSelector
	GetLabels() []*AckNodeSelectorLabels
	SetTaints(v []*AckNodeSelectorTaints) *AckNodeSelector
	GetTaints() []*AckNodeSelectorTaints
}

type AckNodeSelector struct {
	// The list of node labels.
	Labels []*AckNodeSelectorLabels `json:"Labels,omitempty" xml:"Labels,omitempty" type:"Repeated"`
	// The list of node taints.
	Taints []*AckNodeSelectorTaints `json:"Taints,omitempty" xml:"Taints,omitempty" type:"Repeated"`
}

func (s AckNodeSelector) String() string {
	return dara.Prettify(s)
}

func (s AckNodeSelector) GoString() string {
	return s.String()
}

func (s *AckNodeSelector) GetLabels() []*AckNodeSelectorLabels {
	return s.Labels
}

func (s *AckNodeSelector) GetTaints() []*AckNodeSelectorTaints {
	return s.Taints
}

func (s *AckNodeSelector) SetLabels(v []*AckNodeSelectorLabels) *AckNodeSelector {
	s.Labels = v
	return s
}

func (s *AckNodeSelector) SetTaints(v []*AckNodeSelectorTaints) *AckNodeSelector {
	s.Taints = v
	return s
}

func (s *AckNodeSelector) Validate() error {
	if s.Labels != nil {
		for _, item := range s.Labels {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Taints != nil {
		for _, item := range s.Taints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AckNodeSelectorLabels struct {
	// The label key.
	//
	// example:
	//
	// emr
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The label value.
	//
	// example:
	//
	// true
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s AckNodeSelectorLabels) String() string {
	return dara.Prettify(s)
}

func (s AckNodeSelectorLabels) GoString() string {
	return s.String()
}

func (s *AckNodeSelectorLabels) GetKey() *string {
	return s.Key
}

func (s *AckNodeSelectorLabels) GetValue() *string {
	return s.Value
}

func (s *AckNodeSelectorLabels) SetKey(v string) *AckNodeSelectorLabels {
	s.Key = &v
	return s
}

func (s *AckNodeSelectorLabels) SetValue(v string) *AckNodeSelectorLabels {
	s.Value = &v
	return s
}

func (s *AckNodeSelectorLabels) Validate() error {
	return dara.Validate(s)
}

type AckNodeSelectorTaints struct {
	// The taint effect.
	//
	// example:
	//
	// NoSchedule
	Effect *string `json:"Effect,omitempty" xml:"Effect,omitempty"`
	// The taint key.
	//
	// example:
	//
	// emr
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The taint value.
	//
	// example:
	//
	// true
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s AckNodeSelectorTaints) String() string {
	return dara.Prettify(s)
}

func (s AckNodeSelectorTaints) GoString() string {
	return s.String()
}

func (s *AckNodeSelectorTaints) GetEffect() *string {
	return s.Effect
}

func (s *AckNodeSelectorTaints) GetKey() *string {
	return s.Key
}

func (s *AckNodeSelectorTaints) GetValue() *string {
	return s.Value
}

func (s *AckNodeSelectorTaints) SetEffect(v string) *AckNodeSelectorTaints {
	s.Effect = &v
	return s
}

func (s *AckNodeSelectorTaints) SetKey(v string) *AckNodeSelectorTaints {
	s.Key = &v
	return s
}

func (s *AckNodeSelectorTaints) SetValue(v string) *AckNodeSelectorTaints {
	s.Value = &v
	return s
}

func (s *AckNodeSelectorTaints) Validate() error {
	return dara.Validate(s)
}
