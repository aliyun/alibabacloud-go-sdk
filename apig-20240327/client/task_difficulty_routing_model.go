// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTaskDifficultyRouting interface {
	dara.Model
	String() string
	GoString() string
	SetTierShares(v *TaskDifficultyRoutingTierShares) *TaskDifficultyRouting
	GetTierShares() *TaskDifficultyRoutingTierShares
}

type TaskDifficultyRouting struct {
	// The target percentages for the economy, standard, and premium tiers. When specified, all three values must be provided and sum to 100. If omitted, the percentage is equally distributed among the three tiers.
	TierShares *TaskDifficultyRoutingTierShares `json:"tierShares,omitempty" xml:"tierShares,omitempty" type:"Struct"`
}

func (s TaskDifficultyRouting) String() string {
	return dara.Prettify(s)
}

func (s TaskDifficultyRouting) GoString() string {
	return s.String()
}

func (s *TaskDifficultyRouting) GetTierShares() *TaskDifficultyRoutingTierShares {
	return s.TierShares
}

func (s *TaskDifficultyRouting) SetTierShares(v *TaskDifficultyRoutingTierShares) *TaskDifficultyRouting {
	s.TierShares = v
	return s
}

func (s *TaskDifficultyRouting) Validate() error {
	if s.TierShares != nil {
		if err := s.TierShares.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type TaskDifficultyRoutingTierShares struct {
	// The target percentage for the economy tier. Valid values: integers from 0 to 100.
	//
	// example:
	//
	// 30
	Economy *int32 `json:"economy,omitempty" xml:"economy,omitempty"`
	// The target percentage for the premium tier. Valid values: integers from 0 to 100.
	//
	// example:
	//
	// 50
	Premium *int32 `json:"premium,omitempty" xml:"premium,omitempty"`
	// The target percentage for the standard tier. Valid values: integers from 0 to 100.
	//
	// example:
	//
	// 20
	Standard *int32 `json:"standard,omitempty" xml:"standard,omitempty"`
}

func (s TaskDifficultyRoutingTierShares) String() string {
	return dara.Prettify(s)
}

func (s TaskDifficultyRoutingTierShares) GoString() string {
	return s.String()
}

func (s *TaskDifficultyRoutingTierShares) GetEconomy() *int32 {
	return s.Economy
}

func (s *TaskDifficultyRoutingTierShares) GetPremium() *int32 {
	return s.Premium
}

func (s *TaskDifficultyRoutingTierShares) GetStandard() *int32 {
	return s.Standard
}

func (s *TaskDifficultyRoutingTierShares) SetEconomy(v int32) *TaskDifficultyRoutingTierShares {
	s.Economy = &v
	return s
}

func (s *TaskDifficultyRoutingTierShares) SetPremium(v int32) *TaskDifficultyRoutingTierShares {
	s.Premium = &v
	return s
}

func (s *TaskDifficultyRoutingTierShares) SetStandard(v int32) *TaskDifficultyRoutingTierShares {
	s.Standard = &v
	return s
}

func (s *TaskDifficultyRoutingTierShares) Validate() error {
	return dara.Validate(s)
}
